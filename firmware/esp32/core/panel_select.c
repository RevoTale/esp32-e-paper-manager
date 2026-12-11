#include "panel_select.h"
#include <string.h>
bool ep_panel_request_valid(const uint8_t q[EP_PANEL_REQUEST]) {
    return !memcmp(q, "EPP1", 4) && !ep_filled(q + 4, 16, 0) &&
        ep_be32(q + 20) && ep_be32(q + 24) == ep_crc32(q, 24);
}
void ep_panel_receipt(const uint8_t q[EP_PANEL_REQUEST], bool saved, uint8_t reply[EP_PANEL_REPLY]) {
    memcpy(reply, q, 24);
    memcpy(reply, saved ? "EPPA" : "EPPE", 4);
    ep_put_be32(reply + 24, ep_crc32(reply,24));
}
