#include "panel_mono_driver.h"

static const ep_mono_step refresh_f7[] = {CMD(0x22, 0xf7), SEND(0x20), WAIT, END};
static const ep_mono_step sleep_01[] = {CMD(0x10, 0x01), DELAY(200), END};
static const ep_mono_step sleep_03[] = {CMD(0x10, 0x03), DELAY(100), END};

static const ep_mono_step init_42v2[] = {
    WAIT, SEND(0x12), WAIT, CMD(0x21, 0x40, 0x00), CMD(0x3c, 0x05), CMD(0x11, 0x03),
    CMD(0x44, 0x00, 0x31), CMD(0x45, 0x00, 0x00, 0x2b, 0x01),
    CMD(0x4e, 0x00), CMD(0x4f, 0x00, 0x00), WAIT, END
};

const ep_mono_driver p42v2 = {
    .init = init_42v2, .refresh = refresh_f7, .sleep = sleep_01,
    .reset_high_ms = 100, .reset_low_ms = 2, .reset_pulses = 1, .plane = {0x24, 0x26}
};

static const ep_mono_step init_426[] = {
    DELAY(100), WAIT, SEND(0x12), WAIT, CMD(0x18, 0x80), CMD(0x0c, 0xae, 0xc7, 0xc3, 0xc0, 0x80),
    CMD(0x01, 0xdf, 0x01, 0x02), CMD(0x3c, 0x01), CMD(0x11, 0x01),
    CMD(0x44, 0x00, 0x00, 0x1f, 0x03), CMD(0x45, 0xdf, 0x01, 0x00, 0x00),
    CMD(0x4e, 0x00, 0x00), CMD(0x4f, 0x00, 0x00), WAIT, END
};

const ep_mono_driver p426 = {
    .init = init_426, .refresh = refresh_f7, .sleep = sleep_03,
    .reset_high_ms = 100, .reset_low_ms = 2, .settle_ms = 20,
    .reset_pulses = 1, .plane = {0x24}
};

static const ep_mono_step init_133k[] = {
    DELAY(100), WAIT, SEND(0x12), WAIT, CMD(0x0c, 0xae, 0xc7, 0xc3, 0xc0, 0x80),
    CMD(0x01, 0xa7, 0x02, 0x00), CMD(0x11, 0x03),
    CMD(0x44, 0x00, 0x00, 0xbf, 0x03), CMD(0x45, 0x00, 0x00, 0xa7, 0x02),
    CMD(0x3c, 0x01), CMD(0x18, 0x80), CMD(0x4e, 0x00, 0x00), CMD(0x4f, 0x00, 0x00), WAIT, END
};

const ep_mono_driver p133k = {
    .init = init_133k, .refresh = refresh_f7, .sleep = sleep_03,
    .reset_high_ms = 100, .reset_low_ms = 2, .settle_ms = 20,
    .reset_pulses = 1, .plane = {0x24}
};

static const ep_mono_step refresh_12[] = {SEND(0x12), DELAY(100), WAIT, END};
static const ep_mono_step sleep_07[] = {SEND(0x02), WAIT, CMD(0x07, 0xa5), END};

#define LEGACY_NIBBLE_INIT(xhigh, xlow, yhigh, ylow) \
    CMD(0x01, 0x37, 0x00), CMD(0x00, 0xcf, 0x08), CMD(0x06, 0xc7, 0xcc, 0x28), SEND(0x04), WAIT, \
    CMD(0x30, 0x3c), CMD(0x41, 0), CMD(0x50, 0x77), CMD(0x60, 0x22), \
    CMD(0x61, xhigh, xlow, yhigh, ylow), CMD(0x82, 0x1e), CMD(0xe5, 0x03), END

static const ep_mono_step init_583v1[] = {LEGACY_NIBBLE_INIT(0x02, 0x58, 0x01, 0xc0)};
static const ep_mono_step init_75v1[] = {LEGACY_NIBBLE_INIT(0x02, 0x80, 0x01, 0x80)};

const ep_mono_driver p583v1 = {
    .init = init_583v1, .refresh = refresh_12, .sleep = sleep_07,
    .reset_high_ms = 200, .reset_low_ms = 2, .reset_pulses = 1, .ready_high = true,
    .plane = {0x10}, .encoding = {EP_MONO_NIBBLES}
};
const ep_mono_driver p75v1 = {
    .init = init_75v1, .refresh = refresh_12, .sleep = sleep_07,
    .reset_high_ms = 200, .reset_low_ms = 2, .reset_pulses = 1, .ready_high = true,
    .plane = {0x10}, .encoding = {EP_MONO_NIBBLES}
};

static const ep_mono_step init_583v2[] = {
    CMD(0x00, 0x1f), CMD(0x50, 0x21, 0x07), SEND(0x04), DELAY(100), WAIT, END
};
static const ep_mono_step sleep_583v2[] = {CMD(0x50, 0xf7), SEND(0x02), WAIT, CMD(0x07, 0xa5), END};
const ep_mono_driver p583v2 = {
    .init = init_583v2, .refresh = refresh_12, .sleep = sleep_583v2,
    .reset_high_ms = 200, .reset_low_ms = 2, .reset_pulses = 1, .ready_high = true,
    .plane = {0x10, 0x13}
};

// The optical bonding model uses the same current 7.5 V2 waveform. Partial
// support stays with the physically tested profile 1.
static const ep_mono_step init_75gv2[] = {
    CMD(0x01, 0x07, 0x07, 0x3f, 0x3f), CMD(0x06, 0x17, 0x17, 0x28, 0x17),
    SEND(0x04), DELAY(100), WAIT, CMD(0x00, 0x1f), CMD(0x61, 0x03, 0x20, 0x01, 0xe0),
    CMD(0x15, 0), CMD(0x50, 0x10, 0x07), CMD(0x60, 0x22), END
};
const ep_mono_driver p75gv2 = {
    .init = init_75gv2, .refresh = refresh_12, .sleep = sleep_583v2,
    .reset_high_ms = 20, .reset_low_ms = 2, .settle_ms = 5, .reset_pulses = 1,
    .ready_high = true, .plane = {0x10, 0x13}, .encoding = {EP_MONO_INVERT, EP_MONO_RAW}
};
