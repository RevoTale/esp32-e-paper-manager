#include "provision.h"
#include "wifi_usb.h"
#include "panel_select.h"
#include <assert.h>
#include <string.h>

static uint8_t flash[16384];
static int read_data(void *ctx, size_t offset, void *dst, size_t n) {
    (void)ctx; assert(offset + n <= sizeof flash); memcpy(dst, flash + offset, n); return 0;
}
static int write_data(void *ctx, size_t offset, const void *src, size_t n) {
    (void)ctx; assert(offset + n <= sizeof flash); memcpy(flash + offset, src, n); return 0;
}
static int erase_data(void *ctx, size_t offset, size_t n) {
    (void)ctx; assert(offset + n <= 8192); memset(flash + offset, 255, n); return 0;
}
static void checksum(uint8_t *p) { ep_put_be32(p + 508, ep_crc32(p, 508)); }
static void usb_wifi(const ep_flash *io, const uint8_t seed[512]) {
    uint8_t q[EP_WIFI_REQUEST] = {'E','P','W','1',9}, ack[EP_WIFI_REPLY], cfg[512];
    uint64_t gen;
    q[20] = 4; q[21] = 8;
    memcpy(q+22,"home",4); memcpy(q+54,"testpass",8);
    ep_put_be32(q+124,ep_crc32(q,124));
    assert(!ep_wifi_usb_apply(io,NULL,q,ack) && ack[20] == 1);
    assert(ep_wifi_usb_apply(io,seed,q,ack));
    assert(!memcmp(ack,"EPWA",4) && !memcmp(ack+4,q+4,16));
    assert(ep_filled(ack+20,4,0) && ep_crc32(ack,24) == ep_be32(ack+24));
    assert(ep_config_load(io,cfg,&gen) == 1 && gen == 1);
    memcpy(q+22,"away",4); ep_put_be32(q+124,ep_crc32(q,124));
    assert(ep_wifi_usb_apply(io,NULL,q,ack));
    assert(ep_config_load(io,cfg,&gen) == 1 && gen == 2);
    assert(!memcmp(cfg+327,"away",4) && !memcmp(cfg+24,seed+24,303));
    assert(ep_wifi_usb_apply(io,NULL,q,ack));
    assert(ep_config_load(io,cfg,&gen) == 1 && gen == 2);
    q[55] ^= 1;
    assert(!ep_wifi_usb_apply(io,NULL,q,ack) && ack[20] == 1);
    q[20]=200; ep_put_be32(q+124,ep_crc32(q,124));
    assert(!ep_wifi_usb_valid(q));
}

static void panel_select(void) {
    uint8_t q[EP_PANEL_REQUEST] = {'E','P','P','1',9}, ack[EP_PANEL_REPLY];
    ep_put_be32(q+20,24);
    ep_put_be32(q+24,ep_crc32(q,24));
    assert(ep_panel_request_valid(q));
    ep_panel_receipt(q,true,ack);
    assert(!memcmp(ack,"EPPA",4) && !memcmp(q+4,ack+4,20));
    assert(ep_crc32(ack,24) == ep_be32(ack+24));
    ep_panel_receipt(q,false,ack);
    assert(!memcmp(ack,"EPPE",4) && ep_crc32(ack,24)==ep_be32(ack+24));
    q[20]^=1;
    assert(!ep_panel_request_valid(q));
}
int main(void) {
    panel_select();
    ep_flash io = {NULL, read_data, write_data, erase_data};
    uint8_t request[512] = {0}, reply[512], config[512]; uint64_t generation;
    memset(flash, 255, sizeof flash);
    memcpy(request, "EPCQ", 4); request[4] = 2; request[5] = 1; checksum(request);
    assert(ep_provision(&io, request, reply) == 0);
    assert(!memcmp(reply, "EPCR", 4) && reply[6] == 0 && reply[12] == 0);
    request[5] = 2; request[16] = 2;
    request[17] = 4; request[18] = 8; request[19] = 11; request[21] = 20;
    memset(request + 24, 1, 48);
    memcpy(request + 72, "tcp://manager:12345", 18); request[21] = 18;
    memcpy(request + 327, "test", 4); memcpy(request + 359, "password", 8);
    memcpy(request + 422, "Europe/Kyiv", 11); checksum(request);
    assert(ep_provision_readonly(&io, request, reply) == 0 && reply[5] == 2 && reply[12] == 5);
    assert(ep_config_load(&io, config, &generation) == 0);
    request[508] ^= 1;
    assert(ep_provision_readonly(&io, request, reply) != 0);
    request[508] ^= 1;
    assert(ep_provision(&io, request, reply) == 0 && reply[6] == 1 && reply[12] == 0);
    assert(ep_config_load(&io, config, &generation) == 1 && generation == 1);
    assert(config[16] == 2 && !memcmp(config + 40, request + 40, 32));
    assert(ep_filled(reply + 391, 117, 0)); // no secret bytes in public response
    assert(ep_provision(&io, request, reply) == 0 && reply[12] != 0); // no overwrite
    request[5] = 3; request[40] = 3; checksum(request);
    assert(ep_provision(&io, request, reply) == 0 && reply[12] == 0);
    assert(ep_config_load(&io, config, &generation) == 1 && generation == 2);
    request[16] = 1; checksum(request); // explicit ESP32 WPA2, no reinterpretation
    assert(ep_provision(&io, request, reply) != 0);
    request[16] = 2; request[500] = 1; checksum(request);
    assert(ep_provision(&io, request, reply) != 0);
    uint8_t seed[512]; memcpy(seed,config,sizeof seed);
    memset(request + 6, 0, 502); request[5] = 4; checksum(request);
    assert(ep_provision(&io, request, reply) == 0 && reply[6] == 0);
    assert(ep_config_load(&io, config, &generation) == 0);
    usb_wifi(&io,seed);
    for (size_t i = 8192; i < sizeof flash; i++) assert(flash[i] == 255);
}
