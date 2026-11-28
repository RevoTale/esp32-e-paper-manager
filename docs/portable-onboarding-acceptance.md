# Portable onboarding acceptance

[ADR-015](../decisions/015-portable-display-onboarding.md) defines the target. Baseline: v0.3.0, commit 31c337b. The following are release checks.

| Operator step | v0.3.0 evidence | Required verification |
| --- | --- | --- |
| Start the manager and restart with its volume | Clean Compose config stops at required image, bind and enrollment variables. The setup profile imports an existing enrollment. | Start one service without an endpoint, configure it and recreate the container. Verify identity, credentials and device records survive. Exercise migration with an existing v0.3.0 enrollment. |
| Add a display from GUI or CLI | The USB CLI creates enrollment. The private HTML API submits scenes. | Exercise both administration clients against the same service, including unset and invalid passwords. |
| Flash a personalized package | The release script ships an application-only binary. | Verify package creation, layout and code/pin integrity, expiry, single use and recovery from an interrupted enrollment. |
| Set Wi-Fi at the destination | ESP32 setup mode requires an already enrolled TLS configuration. | Bootstrap a fresh board via local phone setup and separately test USB Wi-Fi entry. Check the QR, package, manager and logs for leakage of a synthetic test passphrase. |
| Connect and display HTML | TLS certificate pinning, per-device authentication and the screen acknowledgement path exist. | Verify rejection of the wrong manager, first frame ACK, reconnect after moving to an independent network and a new visible frame. |
| Publish | Release workflow checks firmware checksum/source and publishes two image architectures. | Verify released assets and registry digest against the tested commit. |

The clean Compose interpolation failure was reproduced with the two baseline Compose files and no enrollment settings. It occurs before any service or hardware connection starts.

### Pinned first connection and reconnect

The portable receiver sends EPQ1 and its 16-byte display ID inside verified TLS 1.3.
For a pending ID, the manager requests the single-use proof and the device's
already-persisted key. It acknowledges after the registry commits. When the
device reconnects with an enrolled ID, the manager skips redemption. Both
paths continue with the existing EPN2 authenticated session. Authorization to
exchange frames still requires possession of the device key.

The Dev Container ran the registry and real TLS stream tests three times with
the Go race detector. The production C network client built with ESP-IDF 5.5.5
and the partial-refresh configuration, with an application size of 0xe0c40 bytes.
A separate build directory avoided reusing a CMake cache bound to the previous
workspace mount. Device listener integration, the physical first frame and a
second-network frame remain pending.

### Manager listeners, producer routing and operator commands

Portable mode now starts private HTTP administration, the pinned device TLS
listener and the loopback HTTPS producer API in one process. An enrolled device
has its own renderer, delivery pump, ETag epoch and ACK state. A single enrolled
display supports the existing producer URL. With several enrolled displays,
send the target ID in the X-Epaper-Device header; ambiguous requests get 409.
A submitted revision advances current. Only delivery advances confirmed.
Connection status reflects the last authenticated capability exchange and can
lag a silent disconnect until the next I/O.

Two runs of the built manager using the same private test directory preserved a
CLI-created display. CLI package/card/status and device list routes have been
exercised with synthetic data. A separate producer routing test checked single
and multiple screens, rejected a missing valid bearer, and observed current=1,
confirmed=0 after an offline submission. Manager/CLI and package tests passed
three consecutive race runs. A shell-based loopback HTTPS check was interrupted
because curl is absent in the Dev Container. Real USB flash and hardware ACK
remain pending.

### Upgrade and local USB Wi-Fi

The migration test created synthetic credentials using the v0.3.0 setup
format, then imported into an empty volume. An incorrect host was rejected
before publishing any state. Repeating the import preserved the loopback TLS
pair, producer token, device key, time zone and exact device-facing TLS pin.
A conflicting producer token was rejected. Three race-enabled runs passed.
See [upgrade steps](simple-setup.md#upgrade-a-v030-mobile-installation).

The physical UART accepts a bounded EPW1 request containing only Wi-Fi details
and a random request ID. The EPWA response binds its result to that ID and
contains no credentials. On a blank personalized board, the device generates
its durable key with the ESP-IDF entropy source enabled before starting RF.
On an enrolled board, the journal updates only network details; retrying an
identical configuration preserves its generation. USB confirmation means
verified storage. Connection and frame confirmation are separate manager
observations. ESP-IDF compiled this path; physical USB acceptance is pending.
