#include "dashboard.h"
#include <assert.h>
#include <string.h>

enum { WIDTH = 128, HEIGHT = 24, STRIDE = WIDTH / 8, BYTES = STRIDE * HEIGHT };
typedef struct {
    uint8_t pixels[2][BYTES];
    ep_region area;
    unsigned commits, aborts;
    bool partial, fail;
} fake_panel;
typedef struct {
    ep_dashboard dashboard;
    ep_screen screen;
    fake_panel panel;
    uint8_t retained[BYTES], image[BYTES];
} fixture;

static int begin(void *ctx) {
    fake_panel *p = ctx;
    p->area = (ep_region){.right = WIDTH, .bottom = HEIGHT, .bytes = BYTES};
    p->partial = false;
    return 0;
}

static bool valid(void *ctx, const ep_region *r) {
    (void)ctx;
    return r->bytes <= BYTES;
}

static int begin_region(void *ctx, const ep_region *r) {
    fake_panel *p = ctx;
    assert(valid(p, r));
    p->area = *r;
    p->partial = true;
    return 0;
}

static int write_pixels(void *ctx, uint8_t pass, uint32_t offset, const uint8_t *pixels, size_t n) {
    fake_panel *p = ctx;
    assert(pass < 2 && offset < p->area.bytes && n <= p->area.bytes - offset);
    memcpy(p->pixels[pass] + offset, pixels, n);
    return 0;
}

static int commit(void *ctx) {
    fake_panel *p = ctx;
    if (p->fail) return -1;
    p->commits++;
    return 0;
}

static int abort_frame(void *ctx) {
    fake_panel *p = ctx;
    p->aborts++;
    return 0;
}

static void setup(fixture *f, bool partial) {
    *f = (fixture){0};
    ep_screen *s = &f->screen;
    s->config = (ep_screen_config){.width = WIDTH, .height = HEIGHT, .passes = 2, .minimum_full_ms = 1000};
    ep_sink target = {&f->panel, begin, write_pixels, commit, abort_frame};
    ep_region_sink region = partial ? (ep_region_sink){valid, begin_region} : (ep_region_sink){0};
    assert(!ep_dashboard_init(&f->dashboard, s->config, target, region, f->retained, BYTES - 1));
    assert(ep_dashboard_init(&f->dashboard, s->config, target, region, f->retained, BYTES));
    s->sink = ep_dashboard_sink(&f->dashboard);
    s->regions = ep_dashboard_regions(&f->dashboard);
    assert((s->regions.begin != NULL) == partial);
    assert(!ep_dashboard_status(&f->dashboard, s, 5000));
}

static void full(fixture *f) {
    ep_sink *s = &f->screen.sink;
    memset(f->image, 0x56, sizeof f->image);
    assert(!s->begin(s->context));
    assert(!s->write(s->context, 0, 0, f->image, BYTES));
    assert(!s->write(s->context, 1, 0, f->image, BYTES));
    assert(!s->commit(s->context));
    f->screen.current_image = true;
    f->screen.last_refresh = 5000;
}

static void offline(fixture *f) {
    ep_dashboard *d = &f->dashboard;
    ep_screen *s = &f->screen;
    ep_dashboard_connection(d, true, 5100);
    assert(!ep_dashboard_status(d, s, 5100));
    ep_dashboard_connection(d, false, 5200);
    assert(!ep_dashboard_status(d, s, 8199));
    ep_dashboard_connection(d, true, 8199);
    assert(!ep_dashboard_status(d, s, 8200));
    ep_dashboard_connection(d, true, 9199);
    ep_dashboard_connection(d, false, 9300);
    ep_dashboard_connection(d, false, 12000);
    assert(ep_dashboard_status(d, s, 12300));
    s->last_refresh = 12400;
    assert(d->offline && d->known && s->current_image);
    assert(!ep_dashboard_status(d, s, 22000) && f->panel.commits == 2);
    assert(memcmp(f->retained, f->image, BYTES) == 0);
}

static void full_overlay(void) {
    fixture f;
    setup(&f, false);
    full(&f);
    offline(&f);
    assert(!f.panel.partial);
    unsigned changed = 0;
    for (uint32_t row = 0; row < HEIGHT; row++)
        for (uint32_t col = 0; col < STRIDE; col++) {
            size_t at = row * STRIDE + col;
            bool difference = f.panel.pixels[1][at] != f.image[at];
            if (difference) assert(row >= 3 && col >= 1);
            changed += difference ? 1u : 0u;
        }
    assert(changed > 0);
    ep_dashboard_connection(&f.dashboard, true, 12500);
    assert(!ep_dashboard_status(&f.dashboard, &f.screen, 13399));
    ep_dashboard_connection(&f.dashboard, false, 13400);
    assert(!ep_dashboard_status(&f.dashboard, &f.screen, 13400));
    ep_dashboard_connection(&f.dashboard, true, 14000);
    ep_dashboard_connection(&f.dashboard, true, 15000);
    assert(ep_dashboard_status(&f.dashboard, &f.screen, 15000));
    assert(!f.dashboard.offline && f.screen.current_image && f.panel.commits == 3);
    assert(memcmp(f.panel.pixels[1], f.image, BYTES) == 0);
    assert(!ep_dashboard_status(&f.dashboard, &f.screen, 24000));
}

static void partial_overlay_and_author_update(void) {
    fixture f;
    setup(&f, true);
    full(&f);
    offline(&f);
    assert(f.panel.partial && f.panel.area.left == 8 && f.panel.area.top == 3 && f.panel.area.bytes == 315);
    assert(f.panel.pixels[0][0] == 0x56 && f.panel.pixels[1][0] == 0xff);
    ep_sink *sink = &f.screen.sink;
    ep_region r = {.left = 0, .top = 3, .right = 16, .bottom = 5, .bytes = 4};
    const uint8_t old[4] = {0x56,0x56,0x56,0x56}, fresh[4] = {0x12,0x34,0x78,0x9a};
    assert(f.screen.regions.valid(sink->context, &r));
    assert(!f.screen.regions.begin(sink->context, &r));
    assert(!sink->write(sink->context, 0, 0, old, sizeof old));
    assert(!sink->write(sink->context, 1, 0, fresh, 3));
    assert(!sink->write(sink->context, 1, 3, fresh + 3, 1));
    assert(!sink->commit(sink->context));
    assert(f.panel.pixels[0][0] == 0x56 && f.panel.pixels[0][1] == 0xff);
    assert(f.panel.pixels[1][0] == 0x12 && f.panel.pixels[1][1] == 0xff);
    assert(memcmp(f.retained + 3 * STRIDE, fresh, 2) == 0);
    assert(memcmp(f.retained + 4 * STRIDE, fresh + 2, 2) == 0);
    ep_dashboard_connection(&f.dashboard, true, 13000);
    ep_dashboard_connection(&f.dashboard, true, 14000);
    assert(ep_dashboard_status(&f.dashboard, &f.screen, 14000));
    assert(f.panel.pixels[0][0] == 0xff && f.panel.pixels[1][0] == 0x34);
    assert(!f.dashboard.offline && f.screen.current_image && f.panel.commits == 4);
}

static void failure_invalidates_evidence(void) {
    fixture f;
    setup(&f, false);
    full(&f);
    ep_sink *s = &f.screen.sink;
    assert(!s->begin(s->context));
    assert(!s->write(s->context, 0, 0, f.image, BYTES));
    assert(!s->write(s->context, 1, 0, f.image, 1));
    assert(!s->abort(s->context));
    assert(!f.dashboard.known && f.dashboard.had_image && f.panel.aborts == 1);
    ep_dashboard_connection(&f.dashboard, true, 6000);
    ep_dashboard_connection(&f.dashboard, false, 6100);
    assert(!ep_dashboard_status(&f.dashboard, &f.screen, 10000));
    full(&f);
    f.panel.fail = true;
    assert(ep_dashboard_status(&f.dashboard, &f.screen, 10000));
    assert(f.screen.fatal && !f.screen.current_image && !f.dashboard.known && f.panel.aborts == 2);
}

static void partial_guard_and_full_after_budget(void) {
    fixture f;
    setup(&f, true);
    full(&f);
    f.screen.config.minimum_full_ms = 180000;
    f.screen.last_refresh = 7800;
    ep_dashboard_connection(&f.dashboard, true, 5200);
    ep_dashboard_connection(&f.dashboard, false, 5300);
    assert(!ep_dashboard_status(&f.dashboard, &f.screen, 8799));
    assert(ep_dashboard_status(&f.dashboard, &f.screen, 8800));
    assert(f.panel.partial && f.screen.partial_updates == 1 && f.dashboard.offline);

    f.screen.last_refresh = 8800;
    f.screen.partial_updates = EP_PANEL75_PARTIAL_MAX;
    ep_dashboard_connection(&f.dashboard, true, 9000);
    ep_dashboard_connection(&f.dashboard, true, 10000);
    assert(!ep_dashboard_status(&f.dashboard, &f.screen, 188799));
    assert(ep_dashboard_status(&f.dashboard, &f.screen, 188800));
    assert(!f.panel.partial && !f.screen.partial_updates && !f.dashboard.offline);
    assert(memcmp(f.panel.pixels[1], f.image, BYTES) == 0);
}

static void non_byte_aligned_corner(uint16_t width, uint16_t left, uint16_t top) {
    ep_dashboard d;
    ep_screen_config config = {.width = width, .height = 36, .passes = 1};
    fake_panel p = {0};
    ep_sink sink = {&p, begin, write_pixels, commit, abort_frame};
    uint8_t pixels[16 * 36];
    unsigned stride = ((unsigned)width + 7u) / 8u;
    assert(ep_dashboard_init(&d, config, sink, (ep_region_sink){0}, pixels, stride * config.height));
    assert(d.corner.left == left && d.corner.right == width && d.corner.top == top);
    for (unsigned row = 0; row < config.height; row++) {
        for (unsigned col = 0; col < stride; col++) {
            uint8_t original = 0xa5;
            uint8_t overlay = ep_dashboard_overlay(&d, row, col, original);
            for (unsigned bit = 0; bit < 8; bit++) {
                unsigned x = col * 8 + bit;
                uint8_t mask = (uint8_t)(0x80u >> bit);
                if (row < top || x < left || x >= width) assert((overlay & mask) == (original & mask));
                else if (row == top) assert(overlay & mask);
            }
        }
    }
}

int main(void) {
    full_overlay();
    partial_overlay_and_author_update();
    failure_invalidates_evidence();
    partial_guard_and_full_after_budget();
    non_byte_aligned_corner(122, 2, 15);
    non_byte_aligned_corner(104, 26, 0);
    return 0;
}
