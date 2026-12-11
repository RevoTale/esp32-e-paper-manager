#pragma once
#include "psa/crypto.h"

static inline psa_status_t ep_sha256(const uint8_t *data, size_t size, uint8_t digest[32]) {
    size_t written = 0;
    psa_status_t status = psa_crypto_init();
    if (status == PSA_SUCCESS) status = psa_hash_compute(PSA_ALG_SHA_256, data, size, digest, 32, &written);
    return status == PSA_SUCCESS && written != 32 ? PSA_ERROR_CORRUPTION_DETECTED : status;
}

static inline psa_status_t ep_hash_start(psa_hash_operation_t *hash) {
    psa_status_t status = psa_hash_abort(hash);
    if (status == PSA_SUCCESS) status = psa_hash_setup(hash, PSA_ALG_SHA_256);
    return status;
}

static inline psa_status_t ep_hash_finish(psa_hash_operation_t *hash, uint8_t digest[32]) {
    size_t written = 0;
    psa_status_t status = psa_hash_finish(hash, digest, 32, &written);
    return status == PSA_SUCCESS && written != 32 ? PSA_ERROR_CORRUPTION_DETECTED : status;
}

static inline psa_status_t ep_hmac(const uint8_t key[32], const uint8_t *data, size_t size, uint8_t mac[32]) {
    const psa_algorithm_t algorithm = PSA_ALG_HMAC(PSA_ALG_SHA_256);
    psa_key_attributes_t attributes = PSA_KEY_ATTRIBUTES_INIT;
    psa_set_key_type(&attributes, PSA_KEY_TYPE_HMAC);
    psa_set_key_algorithm(&attributes, algorithm);
    psa_set_key_usage_flags(&attributes, PSA_KEY_USAGE_SIGN_MESSAGE);
    mbedtls_svc_key_id_t id = MBEDTLS_SVC_KEY_ID_INIT;
    psa_status_t status = psa_crypto_init();
    if (status == PSA_SUCCESS) status = psa_import_key(&attributes, key, 32, &id);
    if (status != PSA_SUCCESS) return status;
    size_t written = 0;
    status = psa_mac_compute(id, algorithm, data, size, mac, 32, &written);
    psa_status_t destroyed = psa_destroy_key(id);
    if (status != PSA_SUCCESS) return status;
    return written == 32 ? destroyed : PSA_ERROR_CORRUPTION_DETECTED;
}

static inline psa_status_t ep_gcm_key(const uint8_t key[32], psa_key_usage_t usage, mbedtls_svc_key_id_t *id) {
    psa_key_attributes_t attributes = PSA_KEY_ATTRIBUTES_INIT;
    psa_set_key_type(&attributes, PSA_KEY_TYPE_AES);
    psa_set_key_algorithm(&attributes, PSA_ALG_GCM);
    psa_set_key_usage_flags(&attributes, usage);
    return psa_import_key(&attributes, key, 32, id);
}
