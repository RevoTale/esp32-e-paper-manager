#pragma once
#include "panel75.h"

typedef struct ep_mono_profile {
    ep_screen_config screen;
    const struct ep_mono_driver *driver;
} ep_mono_profile;

typedef struct {
    ep_panel75 trace;
    const ep_mono_profile *profile;
} ep_mono;

// Profile 1 uses the existing 7.5 V2 adapter. Unknown IDs return NULL.
const ep_mono_profile *ep_mono_lookup(uint32_t id);
ep_sink ep_mono_create(ep_mono *, const ep_mono_profile *, ep_panel_io);
