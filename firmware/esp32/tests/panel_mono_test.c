#include "panel_mono_driver.h"
#include <assert.h>
#include <string.h>

typedef struct {
    uint64_t now;
    bool cs, dc, pixel_data, invert_busy, fail_spi;
    int idle_level;
    uint8_t last_command, first_pixel, second_pixel;
    uint32_t bytes, commands[256];
} fake_panel;

static int pin(void *context, ep_panel_pin name, bool high) {
    fake_panel *f = context;
    if (name == EP_CS) f->cs = high;
    if (name == EP_DC) f->dc = high;
    return 0;
}
static int spi(void *context, const uint8_t *data, size_t size) {
    fake_panel *f = context;
    assert(!f->cs && data && size && size <= 64);
    if (f->fail_spi) return -1;
    if (!f->dc) {
        assert(size == 1);
        f->last_command = data[0];
        f->commands[data[0]]++;
    } else if (f->pixel_data && f->last_command != 0x4e && f->last_command != 0x4f) {
        if (!f->bytes) {
            f->first_pixel = data[0];
            if (size > 1) f->second_pixel = data[1];
        }
        f->bytes += (uint32_t)size;
    }
    return 0;
}
static int busy(void *context) {
    fake_panel *f = context;
    return f->invert_busy ? 1 - f->idle_level : f->idle_level;
}
static uint64_t now(void *context) { return ((fake_panel *)context)->now; }
static void delay(void *context, uint32_t us) { ((fake_panel *)context)->now += us; }
static ep_panel_io fake_io(fake_panel *f) { return (ep_panel_io){f, spi, pin, busy, now, delay}; }

static void stream_pass(ep_sink sink, fake_panel *f, const ep_mono_profile *p, uint8_t pass) {
    uint8_t pixels[997]; memset(pixels, 0x80, sizeof pixels);
    uint32_t width = p->screen.width;
    uint32_t stride = (width + 7) / 8, bytes = stride * p->screen.height;
    f->pixel_data = true; f->bytes = 0;
    assert(sink.write(sink.context, pass, 1, pixels, 1) < 0);
    for (uint32_t offset = 0; offset < bytes;) {
        uint32_t count = bytes - offset;
        if (count > sizeof pixels) count = sizeof pixels;
        assert(sink.write(sink.context, pass, offset, pixels, count) == 0);
        offset += count;
    }
    f->pixel_data = false;
    enum ep_mono_encoding enc = p->driver->encoding[pass];
    assert(f->bytes == bytes * (enc == EP_MONO_NIBBLES ? 4 : 1));
    const uint8_t encoded[] = {0x7f, 0x80, 0x03};
    assert(f->first_pixel == encoded[enc]);
    if (enc == EP_MONO_NIBBLES) assert(f->second_pixel == 0x33);
    assert(f->cs);
}

static void complete_profile(const ep_mono_profile *p) {
    fake_panel f = {.idle_level = p->driver->ready_high};
    ep_mono m; ep_sink sink = ep_mono_create(&m, p, fake_io(&f));
    assert(sink.commit(sink.context) < 0);
    assert(sink.begin(sink.context) == 0);
    assert(sink.begin(sink.context) < 0);
    assert(sink.commit(sink.context) < 0);
    for (uint8_t pass = 0; pass < p->screen.passes; pass++) stream_pass(sink, &f, p, pass);
    assert(sink.commit(sink.context) == 0);
    assert(sink.abort(sink.context) == 0);
    assert(sink.commit(sink.context) < 0);
    uint8_t trace[36], diagnostic[11];
    ep_panel_status(&m.trace, trace);
    ep_panel_diagnostic(&m.trace, diagnostic);
    assert(trace[0] == 1 && trace[1] == 2 && ep_le(trace + 4, 4) == 1 && diagnostic[0] == 0);
    assert(ep_le(trace + 20, 4) > 0);
    assert(f.cs && !m.trace.active);
    if (p->driver->row_cursor) assert(f.commands[0x4e] == p->screen.height);
}

static void known_paths(void) {
    const ep_mono_profile *p = ep_mono_lookup(24);
    assert(p && p->screen.width == 960 && p->screen.height == 680 && p->screen.passes == 1);
    fake_panel f = {0}; ep_mono m; ep_sink sink = ep_mono_create(&m, p, fake_io(&f));
    assert(sink.begin(sink.context) == 0);
    stream_pass(sink, &f, p, 0);
    assert(f.commands[0x24] == 1 && f.bytes == 81600);
    f.invert_busy = true;
    uint64_t started = f.now;
    assert(sink.commit(sink.context) < 0);
    assert(f.now - started >= 30000000 && f.now - started < 31000000);
    assert(sink.abort(sink.context) < 0 && !f.commands[0x10]);
    uint8_t diagnostic[11]; ep_panel_diagnostic(&m.trace, diagnostic);
    assert(diagnostic[0] == 1 && diagnostic[1] == 2 && diagnostic[2] == 5 && diagnostic[4] == 0x20);
}

static void failed_stage(void) {
    const ep_mono_profile *p = ep_mono_lookup(21);
    fake_panel f = {.idle_level = 1};
    ep_mono m; ep_sink sink = ep_mono_create(&m, p, fake_io(&f));
    assert(sink.begin(sink.context) == 0);
    assert(sink.write(sink.context, 1, 0, (const uint8_t[]){0}, 1) < 0);
    f.fail_spi = true;
    assert(sink.write(sink.context, 0, 0, (const uint8_t[]){0}, 1) < 0 && f.cs);
    f.fail_spi = false;
    assert(sink.abort(sink.context) == 0);
    assert(f.commands[0x07] == 1 && f.commands[0x12] == 0);
    uint8_t diagnostic[11]; ep_panel_diagnostic(&m.trace, diagnostic);
    assert(diagnostic[0] == 1 && diagnostic[1] == 3 && diagnostic[2] == 3 && diagnostic[4] == 0x10);
}

int main(void) {
    ep_mono unsupported;
    assert(!ep_mono_create(&unsupported, NULL, (ep_panel_io){0}).begin);
    assert(!ep_mono_lookup(0) && !ep_mono_lookup(1) && !ep_mono_lookup(UINT32_MAX));
#define EP_PANEL_LEGACY(id, slug, width, height, passes, driver, floor)
#define EP_PANEL(id, slug, width, height, passes, driver, floor) complete_profile(ep_mono_lookup(id));
#include "../../../internal/panelcatalog/catalog.def"
#undef EP_PANEL
#undef EP_PANEL_LEGACY
    known_paths();
    failed_stage();
}
