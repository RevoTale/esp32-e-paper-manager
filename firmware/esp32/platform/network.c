#include "network.h"
#include "bootstrap.h"
#include "net_io.h"
#include "device_tls.h"
#include "retry.h"
#include "radio.h"
#include "provision.h"
#include "secure.h"
#include "esp_timer.h"
#include "esp_random.h"
#include "mbedtls/platform_util.h"
#include "freertos/task.h"
#include <stdatomic.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

typedef struct {
    ep_channel *channel;
    uint8_t config[512];
    uint64_t epoch, next, live;
    bool blocked;
} network;
static network net;
static portMUX_TYPE lock = portMUX_INITIALIZER_UNLOCKED;
static atomic_uint health;
static atomic_bool bound;
// Detail is independent of the frozen EPS2 health record.
static atomic_uchar phase, previous_failure;
static void step(uint8_t n) { atomic_store(&phase, n); }
void ep_network_details(uint8_t out[4]) {
    uint8_t data[8]; ep_network_health(data);
    out[0] = atomic_load(&phase); out[1] = atomic_load(&previous_failure);
    out[2] = data[3]; out[3] = ep_radio_online() ? 1 : 0;
}
static uint8_t failure_log[20]; // Four {stage, uptime-seconds LE} entries, newest first.
void ep_network_log(uint8_t out[20]) {
    taskENTER_CRITICAL(&lock);
    memcpy(out, failure_log, sizeof failure_log);
    taskEXIT_CRITICAL(&lock);
}
static void record_failure(void) {
    uint8_t stage = atomic_load(&phase);
    uint64_t seconds = (uint64_t)esp_timer_get_time()/1000000;
    atomic_store(&previous_failure, stage);
    taskENTER_CRITICAL(&lock);
    memmove(failure_log+5, failure_log, sizeof failure_log-5);
    failure_log[0]=stage;
    ep_put_le(failure_log+1, seconds>UINT32_MAX ? UINT32_MAX : seconds, 4);
    taskEXIT_CRITICAL(&lock);
}
static void state(unsigned value) {
    unsigned old = atomic_load(&health);
    while (!atomic_compare_exchange_weak(&health, &old, (old & ~255U) | value)) {}
}
static void failed(void) {
    unsigned old = atomic_load(&health), stage = old & 255U, count = (old >> 16) & 255U;
    if (count < 255) count++;
    atomic_store(&health, 6U | stage << 8 | count << 16);
}
void ep_network_health(uint8_t out[8]) {
    unsigned snapshot = atomic_load(&health);
    out[0] = 1; out[1] = (uint8_t)snapshot; out[2] = (uint8_t)(snapshot >> 8); out[3] = (uint8_t)(snapshot >> 16);
    uint64_t seconds = (uint64_t)esp_timer_get_time() / 1000000;
    ep_put_le(out + 4, seconds > UINT32_MAX ? UINT32_MAX : seconds, 4);
}
void ep_network_block(bool blocked) {
    taskENTER_CRITICAL(&lock);
    net.blocked = blocked;
    if (blocked) net.live = 0;
    taskEXIT_CRITICAL(&lock);
}
bool ep_network_live(uint64_t connection) {
    taskENTER_CRITICAL(&lock);
    bool live = !net.blocked && connection && net.live == connection;
    taskEXIT_CRITICAL(&lock);
    return live && ep_radio_online();
}
static bool publish(uint64_t connection) {
    taskENTER_CRITICAL(&lock);
    bool allowed = !net.blocked;
    if (allowed) net.live = connection;
    taskEXIT_CRITICAL(&lock);
    return allowed;
}
static bool blocked(void) {
    taskENTER_CRITICAL(&lock); bool value = net.blocked; taskEXIT_CRITICAL(&lock);
    return value;
}
bool ep_network_authenticated(void) {
    return atomic_load(&bound) && (atomic_load(&health) & 255U) == 5 && ep_radio_online();
}
static const char *pin;
static bool read_bytes(int fd, void *p, size_t n, int64_t deadline, uint64_t connection) {
    return pin ? ep_tls_transfer(fd, p, n, deadline, connection, false) : ep_net_read(fd, p, n, deadline, connection);
}
static bool write_bytes(int fd, void *p, size_t n, int64_t deadline, uint64_t connection) {
    return pin ? ep_tls_transfer(fd, p, n, deadline, connection, true) : ep_net_write(fd, p, n, deadline, connection);
}
static bool bootstrap_checked;
static bool check_bootstrap(int fd, uint64_t connection) {
    uint8_t raw[512], query[20] = {'E','P','Q','1'}, reply = 0;
    if (bootstrap_checked || !pin) return true;
    // A later USB trust change must never disclose the old bootstrap credential.
    bool same = ep_bootstrap_load(raw) && ep_bootstrap_matches(raw, net.config) &&
        raw[68] == net.config[21] && !memcmp(raw + 69, net.config + 72, raw[68]);
    bool ok = true;
    if (same) {
        memcpy(query + 4, net.config + 24, 16);
        int64_t deadline = esp_timer_get_time() + 15000000;
        ok = write_bytes(fd, query, sizeof query, deadline, connection) &&
            read_bytes(fd, &reply, 1, deadline, connection);
        if (ok && reply == 1) {
            ok = write_bytes(fd, raw + 20, 32, deadline, connection) &&
                write_bytes(fd, net.config + 40, 32, deadline, connection) &&
                read_bytes(fd, &reply, 1, deadline, connection);
        }
        ok = ok && reply == 2;
    }
    mbedtls_platform_zeroize(raw, sizeof raw);
    bootstrap_checked = ok;
    return ok;
}
static bool authenticate(int fd, uint64_t connection, ep_secure *session) {
    uint8_t preface[20] = {'E', 'P', 'N', '2'}, challenge[56], auth[72];
    memcpy(preface + 4, net.config + 24, 16);
    int64_t deadline = esp_timer_get_time() + 15000000;
    bool ok = ep_challenge(net.config + 40, net.config + 24, net.epoch, connection, challenge) &&
        write_bytes(fd, preface, sizeof preface, deadline, connection) &&
        write_bytes(fd, challenge, sizeof challenge, deadline, connection) &&
        read_bytes(fd, auth, sizeof auth, deadline, connection) &&
        ep_secure_start(session, net.config + 40, net.config + 24, challenge, auth);
    mbedtls_platform_zeroize(auth, sizeof auth);
    return ok;
}
static bool exchange(int fd, uint64_t connection, ep_secure *session) {
    uint8_t envelope[EP_RECORD + 32]; ep_message request = {.connection = connection}, reply;
    // The manager's authenticated check runs every 20 seconds when idle. The
    // 65-second window starts after each reply, including a long panel commit.
    if (!read_bytes(fd, envelope, 1, esp_timer_get_time() + 65000000, connection)) return false;
    int64_t deadline = esp_timer_get_time() + 5000000;
    if (!read_bytes(fd, envelope + 1, 15, deadline, connection)) return false;
    size_t plain_size = (size_t)envelope[8] * 256 + envelope[9], received;
    if (!plain_size || plain_size > EP_RECORD ||
        !read_bytes(fd, envelope + 16, plain_size + 16, deadline, connection) ||
        !ep_secure_open(session, envelope, plain_size + 32, request.bytes, sizeof request.bytes, &received)) return false;
    ep_record record;
    if (!ep_wire_decode(request.bytes, received, &record) || record.kind == 9) return false;
    request.size = (uint16_t)received;
    if (!ep_channel_exchange(net.channel, &request, &reply) || !ep_network_live(connection)) return false;
    size_t written;
    bool sent = ep_secure_seal(session, reply.bytes, reply.size, envelope, sizeof envelope, &written) &&
        write_bytes(fd, envelope, written, esp_timer_get_time() + 5000000, connection);
    if (sent && record.kind == 3 && reply.size >= EP_HEADER + 2 && !reply.bytes[EP_HEADER + 1])
        atomic_store(&bound, true);
    return sent;
}
static int64_t run_connection(const char *host, const char *port, uint64_t connection) {
    state(3); step(2);
    int fd = ep_net_dial(host, port, connection);
    if (fd < 0) { if (fd == -2) step(8); return 0; }
    int64_t authenticated_us = 0;
    ep_secure session = {0}; state(4); step(3);
    bool ok = !pin || ep_tls_start(fd, host, pin, connection);
    if (!ok && ep_tls_failure_stage()) step(ep_tls_failure_stage());
    if (ok) { step(4); ok = check_bootstrap(fd, connection); }
    if (ok) { step(5); ok = authenticate(fd, connection, &session); }
    if (ok) { step(6);
        state(5);
        int64_t started = esp_timer_get_time();
        while (exchange(fd, connection, &session)) {}
        atomic_store(&bound, false);
        state(6);
        authenticated_us = esp_timer_get_time() - started;
    }
    ep_secure_free(&session);
    if (pin) ep_tls_close();
    close(fd);
    ep_channel_close(net.channel, connection);
    return authenticated_us;
}
static void run(void *context) {
    (void)context;
    if (!ep_radio_open(net.config)) { step(11); record_failure(); failed(); state(7); vTaskDelete(NULL); return; }
    char host[256] = {0}, port[6] = {0};
    size_t length = (size_t)net.config[20] * 256 + net.config[21];
    memcpy(host, net.config + 78, length - 6);
    if (!memcmp(net.config + 72, "tls://", 6)) {
        char *fragment = strchr(host, '#');
        if (!fragment) { state(7); vTaskDelete(NULL); return; }
        *fragment = 0; pin = fragment + 1;
    }
    char *separator = strrchr(host, ':');
    unsigned number = 0;
    for (const char *digit = separator + 1; *digit; digit++) number = number * 10 + (unsigned)(*digit - '0');
    // The validated numeric port may have many leading zeroes. Normalize it;
    // never copy its textual length into the six-byte service-name buffer.
    snprintf(port, sizeof port, "%u", number); *separator = 0;
    unsigned retries = 0;
    for (;;) {
        if (blocked()) { state(0); vTaskDelay(pdMS_TO_TICKS(100)); continue; }
        state(1); step(1);
        int64_t authenticated_us = 0;
        if (ep_radio_join()) {
            if (net.next == UINT64_MAX) { state(7); vTaskDelete(NULL); return; }
            uint64_t connection = ++net.next; // consumed before any challenge bytes
            if (!publish(connection)) continue;
            authenticated_us = run_connection(host, port, connection);
        }
        if (blocked()) continue; // expected USB cancellation is not a failure
        record_failure();
        step(7); failed();
        unsigned delay_ms = ep_retry_delay(&retries, authenticated_us, esp_random());
        int64_t until = esp_timer_get_time() + (int64_t)delay_ms * 1000;
        while (!blocked() && esp_timer_get_time() < until) vTaskDelay(pdMS_TO_TICKS(100));
    }
}
bool ep_network_start(ep_channel *channel, const uint8_t config[512], uint64_t epoch) {
    if (!epoch || !ep_config_valid(config)) { state(7); return false; }
    net.channel = channel; net.epoch = epoch; memcpy(net.config, config, sizeof net.config);
    if (xTaskCreate(run, "ep-network", 12288, NULL, 3, NULL) == pdPASS) return true;
    mbedtls_platform_zeroize(net.config, sizeof net.config);
    state(7); return false;
}
