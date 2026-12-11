#include "panel_mono_driver.h"

#define EP_PANEL_LEGACY(id, slug, w, h, passes, driver, minimum)
#define EP_PANEL(id, slug, w, h, passes, driver, minimum) extern const ep_mono_driver driver;
#include "../../../internal/panelcatalog/catalog.def"
#undef EP_PANEL

// 180 seconds stays a fixed receiver floor for new profiles. It is a conservative
// project policy, not certification of the manufacturer's operating envelope.
static const ep_mono_profile profiles[] = {
#define EP_PANEL(id, slug, w, h, passes, driver, minimum) {{w, h, 1000, 1, passes, id, minimum}, &driver},
#include "../../../internal/panelcatalog/catalog.def"
#undef EP_PANEL
#undef EP_PANEL_LEGACY
};

const ep_mono_profile *ep_mono_lookup(uint32_t id) {
    for (size_t i = 0; i < sizeof profiles / sizeof profiles[0]; i++) {
        if (profiles[i].screen.profile == id) return &profiles[i];
    }
    return NULL;
}
