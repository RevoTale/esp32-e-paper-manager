#include "panel_setting.h"
#include "esp_partition.h"
#include <string.h>

static const esp_partition_t *find_setting(void) {
    return esp_partition_find_first(ESP_PARTITION_TYPE_DATA, ESP_PARTITION_SUBTYPE_ANY, "panel");
}
static bool valid(const esp_partition_t *p) {
    return p && p->subtype == 0x42 && p->address == 0x3f1000 && p->size == 4096 &&
        p->erase_size == 4096 && !p->readonly && !p->encrypted;
}
static bool legacy_layout(void) {
    const esp_partition_t *store = esp_partition_find_first(ESP_PARTITION_TYPE_DATA, 0x40, "epaper");
    const esp_partition_t *app = esp_partition_find_first(ESP_PARTITION_TYPE_APP, ESP_PARTITION_SUBTYPE_APP_FACTORY, "factory");
    if (!store || store->address != 0x3fc000 || store->size != 0x4000 ||
        !app || app->address != 0x10000 || app->size != 0x3e0000) return false;
    // Both previous layouts left the model sector unassigned.
    for (esp_partition_iterator_t it = esp_partition_find(ESP_PARTITION_TYPE_ANY, ESP_PARTITION_SUBTYPE_ANY, NULL);
         it; it = esp_partition_next(it)) {
        const esp_partition_t *entry = esp_partition_get(it);
        if (entry->address < 0x3f2000 && entry->address + entry->size > 0x3f1000) {
            esp_partition_iterator_release(it);
            return false;
        }
    }
    return true;
}
uint32_t ep_panel_setting_load(void) {
    const esp_partition_t *p = find_setting();
    uint8_t data[12];
    if (!p) return legacy_layout() ? 1 : 0;
    if (!valid(p) || esp_partition_read(p, 0, data, sizeof data) != ESP_OK ||
        memcmp(data, "EPM1", 4) || ep_crc32(data, 8) != ep_be32(data + 8)) return 0;
    return ep_be32(data + 4);
}
bool ep_panel_setting_save(uint32_t id) {
    const esp_partition_t *p = find_setting();
    if (!valid(p) || !id) return false;
    if (ep_panel_setting_load() == id) return true;
    uint8_t data[12] = {'E','P','M','1'};
    ep_put_be32(data+4,id);
    ep_put_be32(data+8, ep_crc32(data,8));
    return esp_partition_erase_range(p, 0, 4096) == ESP_OK &&
        esp_partition_write(p, 0, data, sizeof data) == ESP_OK && ep_panel_setting_load() == id;
}
