#include "bootstrap.h"
#include "esp_partition.h"
#include <string.h>

bool ep_bootstrap_load(uint8_t raw[512]) {
    const esp_partition_t *p = esp_partition_find_first(ESP_PARTITION_TYPE_DATA, 0x41, "bootstrap");
    if (!p || p->address != 0x3f0000 || p->size != 4096 ||
        esp_partition_read(p, 0, raw, 512) != ESP_OK) return false;
    size_t n = raw[68];
    return !memcmp(raw, "EPB1", 4) && !ep_filled(raw+4, 16, 0) &&
        !ep_filled(raw+20, 32, 0) && !ep_filled(raw+52, 16, 0) &&
        !memcmp(raw+69, "tls://", 6) && ep_manager_change_endpoint(raw+69, n) &&
        ep_filled(raw+69+n, 512-69-n, 0);
}

bool ep_bootstrap_seed(const uint8_t raw[512], uint8_t config[512]) {
    memset(config, 0, 512);
    config[16] = 2;
    config[19] = 11;
    config[21] = raw[68];
    memcpy(config+24, raw+4, 16);
    memcpy(config+72, raw+69, raw[68]);
    memcpy(config+422, "Europe/Kyiv", 11);
    return true;
}

bool ep_bootstrap_matches(const uint8_t raw[512], const uint8_t config[512]) {
    return !memcmp(raw+4, config+24, 16);
}
