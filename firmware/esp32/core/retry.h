#pragma once
#include <stdint.h>

// Reset only after a stable authenticated session. Failed setup time does not
// count. Jitter keeps displays on the same access point from retrying together.
static inline unsigned ep_retry_delay(unsigned *attempt, int64_t authenticated_us, uint32_t noise) {
    if (authenticated_us >= 60000000) *attempt = 0;
    unsigned delay = 1000U << *attempt;
    if (*attempt < 6) ++*attempt;
    return delay + noise % 501;
}
