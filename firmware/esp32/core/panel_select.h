#pragma once
#include "bytes.h"

enum { EP_PANEL_REQUEST = 28, EP_PANEL_REPLY = 28 };
bool ep_panel_request_valid(const uint8_t request[EP_PANEL_REQUEST]);
void ep_panel_receipt(const uint8_t request[EP_PANEL_REQUEST], bool saved, uint8_t reply[EP_PANEL_REPLY]);
