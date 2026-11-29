# ADR-016 — One private download and a terminal setup command

Accepted 2026-11-29. The operator chooses the computer platform in the private manager GUI. The authenticated download combines release-matched, read-only platform tools with the pending display package. All five platforms share one terminal flow; the browser does not request USB access. The public release contains only generic tools and firmware.

Setup locates its own package and official esptool relative to the executable. The operator selects the port, explicitly confirms a write and enters the Wi-Fi password locally with echo disabled. Changing networks skips flashing. A storage receipt, association/address acquisition, and an authenticated manager session are distinct observations. Passive status queries must not acquire display ownership or block a live network session.

Keep the existing command-line and QR workflows for automation and recovery. Verify coverage, race, native and interoperability tests on the critical path independently of firmware builds, packaging and image publication. Target under five minutes for tests; report measured hosted times separately from build and release.
