#pragma once
#include "screen.h"
// Caller owns the physical sink and records completion time if a draw was attempted.
bool ep_status_render(ep_screen *, ep_sink, unsigned *last, uint64_t now, const uint8_t detail[4]);
