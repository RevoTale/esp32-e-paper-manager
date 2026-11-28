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
