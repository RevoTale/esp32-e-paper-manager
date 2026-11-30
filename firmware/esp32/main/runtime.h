#pragma once
#include "channel.h"
#include "provision.h"
#include "panel75.h"
typedef struct {
    ep_flash flash;
    uint8_t wifi_seed[512];
    ep_screen screen;
    ep_owner owner;
    ep_panel75 panel;
    ep_channel usb, network;
    unsigned status_card;
    bool boot_safe, network_fenced;
} ep_runtime;
void ep_runtime_run(ep_runtime *);
void ep_runtime_status(ep_runtime *, uint64_t now);
