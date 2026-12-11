#include "runtime.h"
#include "panel_setting.h"
#include "storage.h"
#include "uart.h"
#include "usb_receiver.h"
#include "display.h"
#include "display_guard.h"
#include "network.h"
#include "wifi_setup.h"
#include "bootstrap.h"
#include "bootloader_random.h"
#include "esp_random.h"
#include <string.h>
#include <stdlib.h>
#include "esp_mac.h"
#include "esp_task_wdt.h"
#include "mbedtls/platform_util.h"
#include "freertos/task.h"
#include "sdkconfig.h"

static ep_runtime runtime;
static void stop(void) { for (;;) vTaskDelay(portMAX_DELAY); }
void app_main(void) {
    ep_runtime *r = &runtime;
    if (ep_uart_open() != ESP_OK) { stop(); return; }
    uint64_t epoch = 0, generation;
    r->boot_safe = ep_storage_open(&r->flash) == ESP_OK &&
        ep_epoch_reserve(&r->flash, &epoch) == EP_STORE_OK;
    uint8_t config[512], boot[16] = {'E', '3'}, id[16] = {0};
    int stored = ep_config_load(&r->flash, config, &generation);
    if (esp_read_mac(boot + 2, ESP_MAC_WIFI_STA) != ESP_OK) r->boot_safe = false;
    ep_put_be64(boot + 8, epoch);
    if (stored == 1) for (unsigned i = 0; i < 16; i++) id[i] = config[24 + i];
    uint8_t bootstrap[512];
    bool packaged = r->boot_safe && ep_bootstrap_load(bootstrap);
    if (stored == 0 && packaged) {
        ep_bootstrap_seed(bootstrap, config);
        memcpy(r->wifi_seed, config, sizeof r->wifi_seed);
        // RF and ADC are still unused here; disable SAR entropy before starting either.
        bootloader_random_enable();
        esp_fill_random(r->wifi_seed + 40, 32);
        bootloader_random_disable();
    }

    if (r->boot_safe && (stored == 1 || (stored == 0 && packaged))) {
        const uint8_t *ap_secret = packaged && ep_bootstrap_matches(bootstrap, config) ? bootstrap+52 : NULL;
        ep_wifi_setup_boot(&r->flash, config, generation, ap_secret, stored == 0);
    }
    mbedtls_platform_zeroize(bootstrap, sizeof bootstrap);
    ep_panel_io io = {0};
    bool recovery = ep_display_recovery_required();
    uint32_t selected = ep_panel_setting_load();
    const ep_mono_profile *model = ep_mono_lookup(selected);
    bool display_ready = (selected == 1 || model) && ep_display_open(&io) == ESP_OK;
    ep_sink raw = model ? ep_mono_create(&r->panel.mono, model, io) : ep_panel75_create(&r->panel.legacy, io);
    r->trace = model ? &r->panel.mono.trace : &r->panel.legacy;
    ep_sink sink = ep_display_guard(raw);
    const ep_screen_config profile = model ? model->screen : (ep_screen_config){800, 480, 1000, 1, 2, 1, 180000};
    ep_region_sink regions = {0};
#if CONFIG_EP_EXPERIMENTAL_PARTIAL
    if (selected == 1) regions = ep_display_guard_regions(ep_panel75_regions());
#endif
    size_t bytes = (((size_t)profile.width + 7u) / 8u) * profile.height;
    uint8_t *pixels = display_ready && !recovery && r->boot_safe ? malloc(bytes) : NULL;
    bool retained = ep_dashboard_init(&r->dashboard, profile, sink, regions, pixels, bytes);
    if (!retained) free(pixels);
    if (!ep_screen_init(&r->screen, profile, retained ? ep_dashboard_sink(&r->dashboard) : sink, boot, id)) {
        stop(); return;
    }
    if (retained && regions.begin && !ep_screen_regions(&r->screen, ep_dashboard_regions(&r->dashboard))) {
        stop(); return;
    }
    // Keep USB Inspect/Health alive on storage/display initialization failure.
    // A fatal screen rejects Begin before any sink callback can touch hardware.
    r->screen.fatal = !retained;
    r->network_configured = stored == 1;
    r->owner.screen = &r->screen;
    if (!ep_channel_open(&r->usb) || !ep_channel_open(&r->network)) { stop(); return; }
    if (!ep_usb_start(&r->usb)) { stop(); return; }
    if (r->boot_safe && (selected == 1 || model) && stored == 1) ep_network_start(&r->network, config, epoch);
    mbedtls_platform_zeroize(config, sizeof config);
    const esp_task_wdt_config_t watchdog = {.timeout_ms = 60000, .idle_core_mask = 0, .trigger_panic = true};
    if (esp_task_wdt_reconfigure(&watchdog) != ESP_OK || esp_task_wdt_add(NULL) != ESP_OK) { stop(); return; }
    ep_runtime_run(r);
}
