#pragma once
#include "panel_mono.h"

enum ep_mono_action { EP_MONO_END, EP_MONO_COMMAND, EP_MONO_WAIT, EP_MONO_DELAY, EP_MONO_FILL };

typedef struct {
    enum ep_mono_action action;
    uint16_t value;
    uint8_t size;
    const uint8_t *data;
} ep_mono_step;

enum ep_mono_encoding { EP_MONO_INVERT, EP_MONO_RAW, EP_MONO_NIBBLES };

typedef struct ep_mono_driver {
    const ep_mono_step *init, *refresh, *sleep;
    uint16_t reset_high_ms, reset_low_ms, settle_ms;
    uint8_t reset_pulses, poll_command;
    bool ready_high, row_cursor, rewind_second;
    uint8_t plane[2];
    enum ep_mono_encoding encoding[2];
} ep_mono_driver;

// Register data are shared with Waveshare's MIT-licensed C examples
// at d28b3c4cfc78eef1c6cd6e6e3013654e449d2864. See docs/monochrome-profiles.md.
#define CMD(command, ...) {EP_MONO_COMMAND, command, sizeof((const uint8_t[]){__VA_ARGS__}), (const uint8_t[]){__VA_ARGS__}}
#define SEND(command) {EP_MONO_COMMAND, command, 0, NULL}
#define DATA(command, array, count) {EP_MONO_COMMAND, command, count, array}
#define WAIT {EP_MONO_WAIT, 0, 0, NULL}
#define DELAY(ms) {EP_MONO_DELAY, ms, 0, NULL}
#define FILL(command, byte) {EP_MONO_FILL, command, 0, (const uint8_t[]){byte}}
#define END {EP_MONO_END, 0, 0, NULL}
