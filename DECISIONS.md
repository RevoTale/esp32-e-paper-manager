# Decision index

Keep stable IDs, newest first. Each record gives the reason, scope and status. Accepted designs can still await implementation or hardware verification.

| ID | Topic | Reason | Status |
| --- | --- | --- | --- |
| [018](decisions/018-monochrome-panels-and-idle-refresh.md) | One release for manager size, Rev3 monochrome panels and refresh on change | Keep a static dashboard readable for days and show real changes promptly | Accepted for the next update. Multi-panel feasibility verified in vendor source. |
| [017](decisions/017-device-status-and-revocation.md) | Local diagnostics and revocation | Locate failed connections and disconnect retired displays | Accepted |
| [016](decisions/016-terminal-usb-kit.md) | Terminal USB kit | Set up locally with bundled tools | Accepted |
| [015](decisions/015-portable-display-onboarding.md) | One manager, GUI and CLI, one flashable package, local Wi-Fi setup | Prepare the screen once and move it between networks | Accepted for the next update |

## Earlier decisions

The original records retain their platform scope and status.

- [014. Durable device lifetime, host randomness](decisions/014-durable-device-sessions.md)
- [ADR-013: Own the bounded HTML engine in Go](decisions/013-pure-go-render-engine.md)
- [ADR-012: Use Blitz for manager-side HTML/CSS rendering](decisions/012-blitz-manager-renderer.md)
- [ADR-011: Evaluate litehtml as the manager HTML/CSS renderer](decisions/011-litehtml-manager-renderer.md)
- [ADR-010: Use viewport-first markup instead of general CSS (rejected)](decisions/010-viewport-first-markup.md)
- [ADR-009: Render images and custom HTML on the manager](decisions/009-server-image-and-raster-fallback.md)
- [ADR-008: Send resolved render diffs to Pico](decisions/008-server-resolved-render-diff.md)
- [ADR-007: Version the transport-neutral update envelope](decisions/007-version-the-update-envelope.md)
- [ADR-006: Borrow one framebuffer across synchronous display refresh](decisions/006-borrow-frame-storage-synchronously.md)
- [ADR-005: Bound rendering by work, with a watchdog for stalls](decisions/005-bound-rendering-by-work-not-time.md)
- [ADR-004: Provision timezone and use authenticated sender time](decisions/004-provision-timezone-use-sender-time.md)
- [ADR-003: Require WPA3-only Wi-Fi](decisions/003-require-wpa3-only.md)
- [ADR-002: Use generic firmware with USB-only provisioning](decisions/002-generic-firmware-usb-provisioning.md)
- [ADR-001: Use a home manager as the public control plane](decisions/001-home-manager-control-plane.md)
