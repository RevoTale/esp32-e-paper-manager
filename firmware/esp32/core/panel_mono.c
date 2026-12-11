#include "panel_mono_driver.h"
#include <string.h>

static void update_elapsed(ep_panel75 *p) {
    uint64_t now = p->io.now_us(p->io.context);
    uint64_t ms = now >= p->started_us ? (now - p->started_us) / 1000 : 0;
    p->elapsed_ms = ms > UINT32_MAX ? UINT32_MAX : (uint32_t)ms;
}

static int command(ep_panel75 *p, uint8_t code, const uint8_t *data, size_t n) {
    if (!p->failed) { p->command = code; p->busy_flags = 0; update_elapsed(p); }
    if (ep_panel_send_command(p, code)) return -1;
    while (n) {
        size_t chunk = n < 64 ? n : 64;
        if (ep_panel_data(p, data, chunk)) return -1;
        data += chunk; n -= chunk;
    }
    return 0;
}

static int wait_ready(ep_mono *m, unsigned phase) {
    ep_panel75 *p = &m->trace;
    ep_panel_io *io = &p->io;
    const ep_mono_driver *d = m->profile->driver;
    uint64_t start = io->now_us(io->context);
    uint32_t budget = phase == 1 ? 30000000 : (phase == 0 ? 8000000 : 10000000);
    io->delay_us(io->context, 10000);
    for (;;) {
        uint64_t now = io->now_us(io->context);
        if (now < start || now - start >= budget) {
            if (!p->failed) p->error_code = now < start ? 1 : 2;
            return ep_panel_error(p);
        }
        if (d->poll_command && ep_panel_send_command(p, d->poll_command)) return -1;
        int raw = io->busy(io->context);
        if (raw < 0) return ep_panel_error(p);
        if (!p->failed && p->samples[phase] < UINT32_MAX) {
            p->busy_flags = raw ? 3 : 1;
            p->samples[phase]++;
            if (!raw) p->low_samples[phase]++;
        }
        if ((raw != 0) == d->ready_high) {
            io->delay_us(io->context, (uint32_t)d->settle_ms * 1000);
            return 0;
        }
        io->delay_us(io->context, 10000);
    }
}

static int fill_plane(ep_panel75 *p, uint8_t plane, uint8_t value) {
    uint8_t row[64]; memset(row, value, sizeof row);
    if (command(p, plane, NULL, 0)) return -1;
    for (uint32_t left = p->plane_bytes; left;) {
        size_t count = left < sizeof row ? left : sizeof row;
        if (ep_panel_data(p, row, count)) return -1;
        left -= (uint32_t)count;
    }
    return 0;
}

static int sequence(ep_mono *m, const ep_mono_step *s, unsigned phase) {
    ep_panel75 *p = &m->trace;
    for (uint8_t step = 1; s->action != EP_MONO_END; s++, step++) {
        if (!p->failed) { p->phase = (uint8_t)(phase == 0 ? 1 : (phase == 1 ? 5 : 6)); p->step = step; }
        switch (s->action) {
        case EP_MONO_COMMAND:
            if (command(p, (uint8_t)s->value, s->data, s->size)) return -1;
            break;
        case EP_MONO_WAIT:
            if (wait_ready(m, phase)) return -1;
            break;
        case EP_MONO_DELAY:
            p->io.delay_us(p->io.context, (uint32_t)s->value * 1000);
            break;
        case EP_MONO_FILL:
            if (fill_plane(p, (uint8_t)s->value, s->data[0])) return -1;
            break;
        case EP_MONO_END:
            break;
        }
    }
    return 0;
}

static int reset(ep_mono *m) {
    ep_panel75 *p = &m->trace;
    ep_panel_io *io = &p->io;
    const ep_mono_driver *d = m->profile->driver;
    if (io->pin(io->context, EP_CS, true) || io->pin(io->context, EP_DC, false) ||
        io->pin(io->context, EP_RESET, true)) return ep_panel_error(p);
    io->delay_us(io->context, (uint32_t)d->reset_high_ms * 1000);
    for (uint8_t pulse = 0; pulse < d->reset_pulses; pulse++) {
        if (io->pin(io->context, EP_RESET, false)) return ep_panel_error(p);
        io->delay_us(io->context, (uint32_t)d->reset_low_ms * 1000);
        if (io->pin(io->context, EP_RESET, true)) return ep_panel_error(p);
        io->delay_us(io->context, (uint32_t)d->reset_high_ms * 1000);
    }
    return 0;
}

static int begin(void *context) {
    ep_mono *m = context;
    ep_panel75 *p = &m->trace;
    if (p->active) return -1;
    uint32_t cycle = p->cycle < UINT32_MAX ? p->cycle + 1 : p->cycle;
    ep_panel_io io = p->io;
    uint32_t stride = ((uint32_t)m->profile->screen.width + 7) / 8;
    *p = (ep_panel75){.io = io, .cycle = cycle, .started_us = io.now_us(io.context),
        .state = 1, .phase = 1, .active = true, .plane_bytes = stride * m->profile->screen.height};
    return reset(m) || sequence(m, m->profile->driver->init, 0) ? -1 : 0;
}

static void encode_nibbles(uint8_t *dest, const uint8_t *src, size_t n) {
    for (size_t i = 0; i < n; i++) {
        uint8_t bits = src[i];
        for (unsigned pair = 0; pair < 4; pair++) {
            dest[4 * i + pair] = (uint8_t)((bits & 0x80 ? 0 : 0x30) | (bits & 0x40 ? 0 : 0x03));
            bits = (uint8_t)(bits << 2);
        }
    }
}

static int pixels(ep_panel75 *p, enum ep_mono_encoding encoding, const uint8_t *src, size_t n) {
    uint8_t scratch[64];
    if (encoding == EP_MONO_RAW) return ep_panel_data(p, src, n);
    if (encoding == EP_MONO_NIBBLES) {
        encode_nibbles(scratch, src, n);
        return ep_panel_data(p, scratch, n * 4);
    }
    for (size_t i = 0; i < n; i++) scratch[i] = (uint8_t)~src[i];
    return ep_panel_data(p, scratch, n);
}

static int start_row(ep_panel75 *p, uint32_t row) {
    const uint8_t x[] = {0}, y[] = {(uint8_t)row, (uint8_t)(row >> 8)};
    return command(p, 0x4e, x, sizeof x) || command(p, 0x4f, y, sizeof y) ||
        command(p, 0x24, NULL, 0) ? -1 : 0;
}

static int open_plane(ep_panel75 *p, const ep_mono_driver *d, uint8_t pass) {
    const uint8_t origin[2] = {0};
    if (pass == 1 && d->rewind_second &&
        (command(p, 0x4e, origin, sizeof origin) || command(p, 0x4f, origin, sizeof origin))) return -1;
    return command(p, d->plane[pass], NULL, 0);
}
static int stream(ep_mono *m, uint8_t pass, uint32_t offset, const uint8_t *data, size_t n) {
    ep_panel75 *p = &m->trace;
    const ep_mono_driver *d = m->profile->driver;
    uint32_t stride = ((uint32_t)m->profile->screen.width + 7) / 8;
    size_t limit = d->encoding[pass] == EP_MONO_NIBBLES ? 16 : 64;
    if (!d->row_cursor && !offset && open_plane(p, d, pass)) return -1;
    while (n) {
        size_t chunk = n < limit ? n : limit;
        if (d->row_cursor) {
            uint32_t column = offset % stride;
            if (!column && start_row(p, offset / stride)) return -1;
            if (chunk > stride - column) chunk = stride - column;
        }
        if (pixels(p, d->encoding[pass], data, chunk)) return -1;
        n -= chunk; data += chunk; offset += (uint32_t)chunk;
    }
    return 0;
}

static int write_pixels(void *context, uint8_t pass, uint32_t offset, const uint8_t *data, size_t n) {
    ep_mono *m = context;
    ep_panel75 *p = &m->trace;
    if (!p->active || p->failed || pass != p->pass || pass >= m->profile->screen.passes ||
        offset != p->offset || !data || !n || n > p->plane_bytes - offset) return -1;
    p->phase = (uint8_t)(3 + pass); p->step = 1;
    if (stream(m, pass, offset, data, n)) return -1;
    p->offset += (uint32_t)n;
    if (p->offset == p->plane_bytes) { p->offset = 0; p->pass++; }
    return 0;
}

static int sleep_panel(ep_mono *m) {
    ep_panel75 *p = &m->trace;
    if (!p->active) return 0;
    if (sequence(m, m->profile->driver->sleep, 2)) return -1;
    p->active = false; p->state = 3;
    if (!p->failed) update_elapsed(p);
    return 0;
}
static int abort_frame(void *context) {
    ep_mono *m = context;
    // A refresh or shutdown failure may have left the controller busy. Preserve
    // the hardware guard and require recovery before taking new work.
    if (m->trace.failed && m->trace.phase >= 5) return -1;
    return sleep_panel(m);
}
static int commit(void *context) {
    ep_mono *m = context;
    ep_panel75 *p = &m->trace;
    if (!p->active || p->failed || p->pass != m->profile->screen.passes) return -1;
    if (sequence(m, m->profile->driver->refresh, 1) || sleep_panel(m)) return -1;
    p->state = 2;
    return 0;
}

ep_sink ep_mono_create(ep_mono *m, const ep_mono_profile *profile, ep_panel_io io) {
    if (!profile || !profile->driver) return (ep_sink){0};
    *m = (ep_mono){.trace = {.io = io}, .profile = profile};
    return (ep_sink){m, begin, write_pixels, commit, abort_frame};
}
