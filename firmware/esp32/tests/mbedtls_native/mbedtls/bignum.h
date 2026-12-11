#pragma once
// The Espressif fork includes its target bignum wrapper in this host source.
// Forward to the same SDK's software implementation without hardware options.
#include "mbedtls/private/bignum.h"
