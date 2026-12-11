#pragma once
#include "channel.h"
#include "dashboard.h"
#include "provision.h"
#include "panel_mono.h"
typedef struct {
    ep_flash flash;
    uint8_t wifi_seed[512];
    ep_screen screen;
    ep_dashboard dashboard;
    ep_owner owner;
    union { ep_panel75 legacy; ep_mono mono; } panel;
    ep_panel75 *trace;
    ep_channel usb, network;
    unsigned status_card;
    bool boot_safe, network_fenced, network_configured;
} ep_runtime;
void ep_runtime_run(ep_runtime *);
void ep_runtime_status(ep_runtime *, uint64_t now);
