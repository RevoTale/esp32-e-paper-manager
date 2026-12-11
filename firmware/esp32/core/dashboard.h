#pragma once
#include "screen.h"

// Single-owner RAM snapshot of the exact packed dashboard, including its
// manager-supplied timestamp. Storage lives for the lifetime of the sink.
typedef struct {
    ep_sink target;
    ep_region_sink regions;
    ep_screen_config config;
    ep_region region, corner;
    uint8_t *pixels;
    uint32_t stride, bytes, plane, offset;
    uint64_t disconnected, restoring_since;
    uint8_t pass;
    bool active, partial, known, had_image, offline, connected, waiting, restoring;
} ep_dashboard;

bool ep_dashboard_init(ep_dashboard *, ep_screen_config, ep_sink, ep_region_sink,
                       uint8_t *, size_t);
ep_sink ep_dashboard_sink(ep_dashboard *);
ep_region_sink ep_dashboard_regions(const ep_dashboard *);
void ep_dashboard_connection(ep_dashboard *, bool online, uint64_t now);

// The owner calls this only between transactions. True means the physical
// sink was used; the caller records actual completion time even on failure.
bool ep_dashboard_status(ep_dashboard *, ep_screen *, uint64_t now);

// Internal helpers shared with the local overlay implementation.
uint8_t ep_dashboard_overlay(const ep_dashboard *, uint32_t row, uint32_t col, uint8_t original);
