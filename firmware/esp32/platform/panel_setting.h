#pragma once
#include "bytes.h"

// Zero means unconfigured or unreadable. Only the legacy partition layout uses ID 1 by default.
uint32_t ep_panel_setting_load(void);
bool ep_panel_setting_save(uint32_t id);
