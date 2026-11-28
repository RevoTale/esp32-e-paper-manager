#include "wifi_usb.h"
#include <string.h>
bool ep_wifi_usb_valid(const uint8_t q[EP_WIFI_REQUEST]) {
    size_t s = q[20], p = q[21];
    return !memcmp(q, "EPW1", 4) && !ep_filled(q + 4, 16, 0) &&
        s >= 1 && s <= 32 && p >= 8 && p <= 63 &&
        ep_filled(q + 22 + s, 32 - s, 0) && ep_filled(q + 54 + p, 70 - p, 0) &&
        ep_crc32(q,124) == ep_be32(q + 124);
}
bool ep_wifi_usb_apply(const ep_flash *flash, const uint8_t *seed,
                       const uint8_t q[EP_WIFI_REQUEST], uint8_t reply[EP_WIFI_REPLY]) {
    uint8_t cfg[512]; uint64_t generation;
    int state = flash ? ep_config_load(flash, cfg, &generation) : 3;
    bool fresh = state == 0 && seed;
    bool allowed = ep_wifi_usb_valid(q) && (state == 1 || fresh);
    if (allowed) {
        if (fresh) memcpy(cfg,seed,sizeof cfg);
        cfg[17] = q[20]; cfg[18] = q[21];
        memcpy(cfg+327,q+22,95);
        allowed = fresh ? ep_config_create_wifi(flash,cfg) : ep_config_save_wifi(flash,cfg,generation);
    }
    // Wipe the local copy even when the previous config could not be loaded.
    volatile uint8_t *v = cfg;
    for (size_t i=0;i<sizeof cfg;i++) v[i]=0;
    memset(reply,0,EP_WIFI_REPLY);
    memcpy(reply,"EPWA",4); memcpy(reply+4,q+4,16); reply[20]=allowed ? 0 : 1;
    ep_put_be32(reply+24,ep_crc32(reply,24));
    return allowed;
}
