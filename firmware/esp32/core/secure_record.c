#include "secure.h"
#include "mbedtls/platform_util.h"
#include <string.h>

bool ep_secure_open(ep_secure *s, const uint8_t *wire, size_t size, uint8_t *plain,
                    size_t capacity, size_t *written) {
    *written = 0;
    if (!s->ready || size < 32 || size > 1088) return false;
    size_t length = (size_t)wire[8] * 256 + wire[9];
    if (length > 1056 || length > capacity || length + 32 != size || !ep_filled(wire + 10, 6, 0) ||
        s->receive_sequence == UINT64_MAX || ep_be64(wire) != s->receive_sequence) return false;
    uint8_t nonce[12], scratch[1056];
    memcpy(nonce, "H2D1", 4); ep_put_be64(nonce + 4, s->receive_sequence);
    size_t decoded = 0;
    bool ok = psa_aead_decrypt(s->receive, PSA_ALG_GCM, nonce, sizeof nonce, wire, 16,
        wire + 16, length + 16, scratch, sizeof scratch, &decoded) == PSA_SUCCESS && decoded == length;
    if (ok) { memcpy(plain, scratch, length); *written = length; s->receive_sequence++; }
    mbedtls_platform_zeroize(scratch, sizeof scratch);
    return ok;
}
bool ep_secure_seal(ep_secure *s, const uint8_t *plain, size_t size, uint8_t *wire,
                    size_t capacity, size_t *written) {
    *written = 0;
    if (!s->ready || size > 1056 || capacity < size + 32 || s->send_sequence == UINT64_MAX) return false;
    uint8_t nonce[12]; memcpy(nonce, "D2H1", 4); ep_put_be64(nonce + 4, s->send_sequence);
    memset(wire, 0, 16); ep_put_be64(wire, s->send_sequence);
    wire[8] = (uint8_t)(size >> 8); wire[9] = (uint8_t)size;
    // Consume before encrypting. Even a failed seal must not retry this nonce.
    s->send_sequence++;
    size_t encoded = 0;
    bool ok = psa_aead_encrypt(s->send, PSA_ALG_GCM, nonce, sizeof nonce, wire, 16,
        plain, size, wire + 16, capacity - 16, &encoded) == PSA_SUCCESS && encoded == size + 16;
    if (ok) *written = size + 32;
    return ok;
}
