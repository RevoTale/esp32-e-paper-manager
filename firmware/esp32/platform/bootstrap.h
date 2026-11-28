#pragma once
#include "provision.h"

// Optional partition, absent on boards that still use the v0.3.0 flash map.
bool ep_bootstrap_load(uint8_t raw[512]);
bool ep_bootstrap_seed(const uint8_t raw[512], uint8_t config[512]);
bool ep_bootstrap_matches(const uint8_t raw[512], const uint8_t config[512]);
