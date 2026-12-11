#include "dashboard.h"

enum { OUTAGE_DELAY_MS = 3000, RESTORE_DELAY_MS = 1000 };

// Match the timestamp's border and scale 5x7 glyphs to fit inside it.
static bool ink(uint32_t x, uint32_t y, uint32_t width, uint32_t height) {
    static const uint8_t font[7][5] = {
        {62,65,65,65,62}, {127,9,9,9,1}, {127,9,9,9,1}, {127,64,64,64,64},
        {65,65,127,65,65}, {127,2,4,8,127}, {127,73,73,73,65},
    };
    if (!x || x + 1u == width || !y || y + 1u == height) return true;
    uint32_t scale = width >= 86 && height >= 18 ? 2u : 1u;
    uint32_t left = (width - 41u * scale) / 2u;
    uint32_t top = (height - 7u * scale) / 2u;
    if (x < left || x >= left + 41u * scale || y < top || y >= top + 7u * scale) return false;
    uint32_t col = (x - left) / scale;
    return col % 6u < 5u && (font[col / 6u][col % 6u] & (1u << ((y - top) / scale)));
}

uint8_t ep_dashboard_overlay(const ep_dashboard *d, uint32_t row, uint32_t col, uint8_t original) {
    const ep_region *c = &d->corner;
    uint32_t x = col * 8u;
    if (row < c->top || row >= c->bottom || x + 8u <= c->left || x >= c->right) return original;
    uint32_t width = (uint32_t)(c->right - c->left);
    uint32_t height = (uint32_t)(c->bottom - c->top);
    for (unsigned i = 0; i < 8; i++) {
        if (x + i < c->left || x + i >= c->right) continue;
        uint8_t mask = (uint8_t)(0x80u >> i);
        if (ink(x + i - c->left, row - c->top, width, height)) original |= mask;
        else original &= (uint8_t)~mask;
    }
    return original;
}

void ep_dashboard_connection(ep_dashboard *d, bool online, uint64_t now) {
    if (online) {
        if (d->waiting && !d->restoring) {
            d->restoring = true;
            d->restoring_since = now;
        }
        if (d->restoring && (now < d->restoring_since || now - d->restoring_since < RESTORE_DELAY_MS)) return;
        d->restoring = false;
        d->connected = true;
        d->waiting = false;
    } else {
        d->restoring = false;
        if (d->connected) {
            d->connected = false;
            d->waiting = true;
            d->disconnected = now;
        }
    }
}

static int draw_pass(ep_dashboard *d, const ep_region *area, uint8_t pass, bool overlay) {
    uint32_t stride = ((uint32_t)area->right + 7u) / 8u - area->left / 8u;
    for (uint32_t row = area->top; row < area->bottom; row++) {
        for (uint32_t at = 0; at < stride;) {
            uint8_t scratch[64];
            uint32_t col = area->left / 8u + at;
            uint32_t count = stride - at;
            if (count > sizeof scratch) count = sizeof scratch;
            const uint8_t *pixels = d->pixels + row * d->stride + col;
            if (overlay) {
                for (uint32_t i = 0; i < count; i++) {
                    uint32_t x = col + i;
                    scratch[i] = ep_dashboard_overlay(d, row, x, pixels[i]);
                }
            }
            uint32_t offset = (row - area->top) * stride + at;
            if (d->target.write(d->target.context, pass, offset, overlay ? scratch : pixels, count)) return -1;
            at += count;
        }
    }
    return 0;
}

static int draw(ep_dashboard *d, bool offline, bool partial) {
    ep_region full = {.right = d->config.width, .bottom = d->config.height};
    const ep_region *area = partial ? &d->corner : &full;
    int result = partial ? d->regions.begin(d->target.context, area) : d->target.begin(d->target.context);
    for (uint8_t pass = 0; !result && pass < d->config.passes; pass++) {
        bool overlay = partial && pass == 0 ? d->offline : offline;
        result = draw_pass(d, area, pass, overlay);
    }
    return result ? result : d->target.commit(d->target.context);
}

bool ep_dashboard_status(ep_dashboard *d, ep_screen *s, uint64_t now) {
    if (!d->known || d->active || s->fatal || s->state == 1 || s->state == 2 || now < s->last_refresh) return false;
    bool show = d->waiting && !d->restoring && now >= d->disconnected &&
        now - d->disconnected >= OUTAGE_DELAY_MS;
    if (d->offline ? !d->connected : !show) return false;
    bool partial = d->regions.begin != NULL;
    if (partial) {
        uint8_t admission = ep_screen_partial_admission(s, d->corner.bytes, EP_PANEL75_PARTIAL_MS, now);
        if (admission && admission != 5) return false;
        partial = admission == 0;
    }
    if (!partial && now - s->last_refresh < s->config.minimum_full_ms) return false;
    if (draw(d, show, partial)) {
        (void)d->target.abort(d->target.context);
        d->known = s->current_image = false;
        s->fatal = true;
    } else {
        d->offline = show;
        ep_screen_count_refresh(s, partial);
    }
    return true;
}
