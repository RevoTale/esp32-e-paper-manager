#pragma once
#include <stdbool.h>
#include <stdint.h>
bool ep_radio_open(const uint8_t config[512]);
bool ep_radio_prepare_setup(void);
bool ep_radio_join(void);
bool ep_radio_online(void);
bool ep_radio_configure(const uint8_t config[512]);
bool ep_radio_matches(const uint8_t config[512]);
