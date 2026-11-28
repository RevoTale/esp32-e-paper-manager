#pragma once
#include "provision.h"

enum { EP_WIFI_REQUEST = 128, EP_WIFI_REPLY = 28 };
// Physical UART only. The owner supplies a seed for a blank, personalized board.
bool ep_wifi_usb_valid(const uint8_t request[EP_WIFI_REQUEST]);
bool ep_wifi_usb_apply(const ep_flash *flash, const uint8_t *seed,
                       const uint8_t request[EP_WIFI_REQUEST], uint8_t reply[EP_WIFI_REPLY]);
