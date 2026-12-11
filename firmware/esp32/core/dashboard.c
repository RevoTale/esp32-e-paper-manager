#include "dashboard.h"
#include <string.h>

// The same raster geometry as refreshstamp.Bounds (normal and stacked).
enum { CORNER_WIDTH = 120, CORNER_HEIGHT = 21, STACK_WIDTH = 78, STACK_HEIGHT = 36 };

bool ep_dashboard_init(ep_dashboard *d, ep_screen_config config, ep_sink sink,
                       ep_region_sink regions, uint8_t *pixels, size_t size) {
    uint32_t stride = ((uint32_t)config.width + 7u) / 8u;
    uint32_t bytes = stride * config.height;
    uint16_t width = config.width >= CORNER_WIDTH ? CORNER_WIDTH : STACK_WIDTH;
    uint16_t height = config.width >= CORNER_WIDTH ? CORNER_HEIGHT : STACK_HEIGHT;
    if (config.width < width || config.height < height ||
        config.passes < 1 || config.passes > 2 || !pixels || size != bytes ||
        !sink.begin || !sink.write || !sink.commit || !sink.abort ||
        (!!regions.valid != !!regions.begin) || (regions.begin && config.passes != 2)) return false;
    *d = (ep_dashboard){.target = sink, .regions = regions, .config = config,
        .pixels = pixels, .stride = stride, .bytes = bytes};
    d->corner = (ep_region){.left = (uint16_t)(config.width - width), .right = config.width,
        .top = (uint16_t)(config.height - height), .bottom = config.height, .bytes = (uint32_t)width / 8u * height};
    return !regions.valid || (d->corner.left % 8u == 0 && d->corner.right % 8u == 0 &&
        regions.valid(sink.context, &d->corner));
}

static int begin(ep_dashboard *d, bool partial, uint32_t bytes) {
    if (d->active || (partial && !d->known)) return -1;
    d->active = true;
    d->partial = partial;
    d->offset = 0;
    d->pass = 0;
    d->plane = bytes;
    return partial ? d->regions.begin(d->target.context, &d->region) :
        d->target.begin(d->target.context);
}

static int begin_full(void *ctx) {
    ep_dashboard *d = ctx;
    return begin(d, false, d->bytes);
}

static bool region_valid(void *ctx, const ep_region *r) {
    ep_dashboard *d = ctx;
    return r && r->left < r->right && r->top < r->bottom &&
        r->right <= d->config.width && r->bottom <= d->config.height &&
        r->left % 8u == 0 && r->right % 8u == 0 &&
        r->bytes == (uint32_t)(r->right - r->left) / 8u * (uint32_t)(r->bottom - r->top) &&
        d->regions.valid(d->target.context, r);
}

static int begin_region(void *ctx, const ep_region *r) {
    ep_dashboard *d = ctx;
    if (!region_valid(ctx, r) || d->active) return -1;
    d->region = *r;
    return begin(d, true, r->bytes);
}

static int write_region(ep_dashboard *d, uint8_t pass, uint32_t offset,
                        const uint8_t *bytes, size_t n) {
    if (!d->offline) {
        if (d->target.write(d->target.context, pass, offset, bytes, n)) return -1;
        if (pass == 0) return 0;
    }
    uint32_t stride = (uint32_t)(d->region.right - d->region.left) / 8u;
    while (n) {
        uint8_t scratch[64];
        uint32_t row = d->region.top + offset / stride;
        uint32_t col = d->region.left / 8u + offset % stride;
        size_t count = stride - offset % stride;
        if (count > n) count = n;
        if (d->offline) {
            if (count > sizeof scratch) count = sizeof scratch;
            for (size_t i = 0; i < count; i++) {
                uint32_t x = col + (uint32_t)i;
                scratch[i] = ep_dashboard_overlay(d, row, x, bytes[i]);
            }
            if (d->target.write(d->target.context, pass, offset, scratch, count)) return -1;
        }
        if (pass == 1) memcpy(d->pixels + row * d->stride + col, bytes, count);
        offset += (uint32_t)count;
        bytes += count;
        n -= count;
    }
    return 0;
}

static int write_pixels(void *ctx, uint8_t pass, uint32_t offset, const uint8_t *bytes, size_t n) {
    ep_dashboard *d = ctx;
    if (!d->active || !bytes || !n || pass != d->pass || pass >= d->config.passes ||
        offset != d->offset || n > d->plane - offset) return -1;
    int result = d->partial ? write_region(d, pass, offset, bytes, n) :
        d->target.write(d->target.context, pass, offset, bytes, n);
    if (result) return result;
    if (!d->partial && pass + 1u == d->config.passes) memcpy(d->pixels + offset, bytes, n);
    d->offset += (uint32_t)n;
    if (d->offset == d->plane) { d->offset = 0; d->pass++; }
    return 0;
}

static int commit(void *ctx) {
    ep_dashboard *d = ctx;
    if (!d->active || d->pass != d->config.passes) return -1;
    if (d->target.commit(d->target.context)) return -1;
    d->active = false;
    d->known = d->had_image = true;
    if (!d->partial) d->offline = false;
    return 0;
}

static int abort_frame(void *ctx) {
    ep_dashboard *d = ctx;
    d->active = d->known = d->offline = false;
    return d->target.abort(d->target.context);
}

ep_sink ep_dashboard_sink(ep_dashboard *d) {
    return (ep_sink){d, begin_full, write_pixels, commit, abort_frame};
}

ep_region_sink ep_dashboard_regions(const ep_dashboard *d) {
    if (!d->regions.begin || d->config.passes != 2) return (ep_region_sink){0};
    return (ep_region_sink){region_valid, begin_region};
}
