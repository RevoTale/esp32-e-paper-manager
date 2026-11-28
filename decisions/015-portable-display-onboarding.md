# ADR-015: Set up a portable ESP32 display through one manager

## Status

Accepted for the next update on 2026-11-28. The implementation is in PR #9. Physical acceptance is pending. The [v0.3.0 setup guide](../docs/simple-setup.md) remains the operating procedure for that release.

## Context

The owner wants to start one Docker service, open its interface, download a file, flash a screen and see whether it works. The person preparing the screen may never know the destination Wi-Fi password. v0.3.0 already supports pinned TLS and changing Wi-Fi on an enrolled screen. Initial setup currently requires a separate Compose setup service, enrollment file and USB certificate binding.

## Decision

Deliver the following as one update to the ESP32 firmware, manager and operator tooling.

1. **Start the manager.** One Compose service runs one manager container with one persistent volume. On first start it prepares its identity and credentials. Later starts reuse them. The GUI serves HTTP on a private management endpoint and authenticates the operator with `EPAPER_ADMIN_PASSWORD`. The operator chooses how to protect access, for example with HTTPS at a reverse proxy, WireGuard, or an SSH tunnel. The container does not require a GUI certificate. With an unset or empty password, administrative access stays closed. Only the device listener needs public reachability.
2. **Add a display.** The network GUI and CLI use the same manager operations to add a display, obtain its flashable package and read status. Set the device-facing manager address once through either the GUI or CLI and persist it in the manager volume. Use a stable DNS name or IPv4 address and port reachable from the destination network. Automated deployments may supply the address through `EPAPER_PUBLIC_ENDPOINT`. The manager must start with this variable unset so the operator can configure the address interactively before generating a flashable package. The management interface may have a different address.
3. **Flash one file locally.** Package the common released application with the endpoint, public certificate pin and a short-lived, single-use enrollment credential. The operator downloads one device-specific file and flashes it on the computer connected by USB. Keep the file private after enrollment as well. It also contains the setup network password used for subsequent Wi-Fi changes.
4. **Enter Wi-Fi at the destination.** Local USB input or a physically activated, password-protected setup network lets the owner enter Wi-Fi credentials before the screen can reach the manager. The phone opens a local page served by the ESP32. The owner of the destination network can enter its password there from their own phone. The manager GUI handles the flashable package and device status. It never requests or receives the Wi-Fi password. Packages and manager logs must omit it. During preparation, save or print the private QR setup card for this screen. At the destination the physical setup button and card suffice to open the local setup page without a manager account or access to the manager GUI. Keep any Vikunja token with its adapter.
5. **Connect and confirm.** The ESP32 initiates TLS, verifies the pinned manager and redeems the enrollment credential over that connection. Show manager connection and first acknowledged frame as separate states in both interfaces. Moving to another Wi-Fi network preserves the device identity and manager trust.

## Consequences and verification

A personalized package removes manual certificate handling for the operator. Its enrollment credential must expire and resist reuse. Losing the persistent volume can lose the manager identity and device records. The existing USB enrollment contract in [ADR-002](002-generic-firmware-usb-provisioning.md) still describes the original Pico design.

Before calling the update complete, exercise first setup through both GUI and CLI, persistence after container recreation, rejection of an untrusted manager and expired or reused enrollment credentials. On a real ESP32, verify first-time local Wi-Fi setup using the saved card while the manager GUI is unreachable and a confirmed frame after moving to an independent network without re-enrollment.

The enrollment window is 24 hours. The [operator guide](../docs/portable-setup.md) lists the GUI and CLI steps. The [v0.3.0 migration](../docs/simple-setup.md#upgrade-a-v030-mobile-installation) preserves the existing mobile identity, device key and producer credentials.

Source: owner discussion on 2026-11-28 covering single-service deployment, GUI/CLI parity, portable Wi-Fi and delivery as one update.
