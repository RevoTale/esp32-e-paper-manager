# Set up a portable Waveshare ESP32 Rev3 screen

Use the version-matched manager, operator CLI and Waveshare ESP32 e-Paper
Driver Board Rev3 with an exact model in the [monochrome catalog](monochrome-profiles.md).

1. Download the release's Compose file or copy `compose.yaml` from its tag.
   Set `EPAPER_ADMIN_PASSWORD` using your deployment's secret environment, then
   run `docker compose up -d`. The named volume holds identities and credentials.
2. Open `http://127.0.0.1:8080` through your chosen private access method.
   Sign in as `admin`. Set the stable DNS name or IPv4 address and TCP port
   reachable by the device, for example `paper.example.net:9757`. For travel,
   direct this publicly reachable TCP port to the device listener. The admin
   interface stays private. A blank password disables administration.
3. Add a display. Download its ZIP and save or print its QR card. The initial
   enrollment expires after 24 hours. Both the ZIP and the card contain the password for the display's setup
   network. Keep them private even after enrollment. Save the card for future moves.
4. Choose your OS in the admin page. Extract the personalized ZIP, connect USB and open a terminal in that folder. Run `./epaperctl setup` or, on Windows, `.\epaperctl.exe setup`. The setup command uses the bundled esptool. Select the USB port, enter the model and revision from the panel label, and confirm before writing. Each device saves its selection locally. The manager reads the profile after authentication and renders at its native resolution.
   After writing the firmware, the installer inspects the saved profile over USB. This works even when the previous firmware had no inspection command. A matching profile is preserved. If the kit belongs to another display identity, confirm replacement to clear the old key and Wi-Fi. For the same display ID with a changed address or TLS pin, confirm the endpoint update to keep its device key. Declining leaves the saved profile intact; the firmware has already been written. A fresh identity needs a valid enrollment on the target manager.
5. Enter your Wi-Fi details at the hidden password prompt. Wait for Wi-Fi and authenticated manager status. To change Wi-Fi, run setup again and choose option 2. Alternatively, hold S1/BOOT briefly within three seconds of normal startup and use the private QR card to configure Wi-Fi over the local setup network.
6. Submit trusted HTML using the [producer API](screen-api.md). Its loopback
   HTTPS endpoint is `https://127.0.0.1:8443` inside the manager's network
   namespace. Give the producer read-only access to volume subpath
   `portable/credentials/api` for its API token and public loopback certificate.
   If several displays are enrolled, send `X-Epaper-Device: DISPLAY_ID`.
7. Refresh the GUI status. **Connected** means manager and receiver exchanged
   capabilities. **Confirmed frame N** means the receiver acknowledged that
   revision. A moving display keeps its saved manager identity and device key.
   Use the same card or USB command to change only its destination network.

The first ZIP download for each platform requires outbound HTTPS from the
manager to GitHub. After the manager caches the verified platform tools in
the named volume, it can build personalized ZIPs for that platform offline.
If an image update changes the platform tools, the next download fetches the
new release copy.

If the display connects before its first dashboard appears, check **Confirmed frame**.
A configured receiver keeps the panel contents through startup; it does not draw
a status card over the existing dashboard. Before the first dashboard is confirmed,
the setup diagnostic card can show connection progress. When the receiver reports a refresh cooldown, the manager keeps the connection, queries
the refused transaction and waits for the reported remaining time before
delivering the latest scene. For example, a 12-second receiver cooldown under
a 180-second policy permits a retry after 12 seconds once other guards have
expired. An unknown result or a missing interval retains the normal guard.
You can leave the display powered throughout.

## Container readiness

Use the exec-form Docker healthcheck `["CMD", "/usr/local/bin/epaper-manager", "healthcheck"]` for the default /data mount. The distroless image cannot run shell probes. This command checks that the producer token and public certificate are nonempty regular files before a producer mounts their directory. It does not require an enrolled display or read credential contents.

## CLI equivalents

Set `EPAPER_ADMIN_PASSWORD` in the operator environment. For a forwarded
admin endpoint, give `-server URL` before the operation. The card and package
commands create private files and refuse to replace existing files.

```sh
./epaperctl endpoint paper.example.net:9757
./epaperctl device add "Kitchen"
./epaperctl device list
./epaperctl device package DISPLAY_ID epaper-display.zip
./epaperctl device card DISPLAY_ID setup-card.png
./epaperctl device status DISPLAY_ID
```

Back up the manager volume privately. For an existing pinned device use the
[v0.3.0 migration](simple-setup.md#upgrade-a-v030-mobile-installation).

The public platform ZIP contains tools only. Download the personalized ZIP from the manager when setting up a new screen. Its `display.zip` is private. Setup on the USB host reads it relative to the executable, regardless of the working directory. Running option 2 on an enrolled screen keeps the key and manager address.

If the port list is empty, check that the USB cable carries data. If Linux reports permission denied, grant the operator access to that serial device using the distribution's serial-device group and reopen the terminal. Leave the port closed in other serial monitors. A missing USB receipt or a manager timeout is not a reason to reflash: first check the device, network and endpoint. Only an authenticated session produces the final success message.

### Wi-Fi connected but enrollment is pending

Leave the display powered. Run the kit's read-only command with the same USB
port selected during setup, for example `./epaperctl diagnose -port /dev/cu.usbmodem123`.
It reports the current stage, the last failed stage and the retry count since boot.
On Windows use `epaperctl.exe diagnose -port COM4` with your port.
A successful TCP probe from a laptop only verifies the laptop's route.

| Last failed stage | What to check |
| --- | --- |
| Wi-Fi join | Station signal, credentials and compatible access point |
| DNS resolution | Device-facing hostname resolves on the display's network |
| TCP connect | Published device port, routing and firewall |
| TLS verification | Correct device listener, manager identity and kit pin |
| Bootstrap enrollment | Manager logs, pending kit expiry, deleted device or different manager volume |
| Device authentication | Manager has the key for this display |
| Authenticated session | An established link ended. Check whether the next attempt succeeds |

An idle manager sends an authenticated heartbeat every 20 seconds. The receiver
allows 65 seconds of silent network time, then waits three seconds before marking
the dashboard offline once. On the region-capable 7.5-inch V2, only the status
corner changes, subject to the partial-refresh limit and physical cooldown.
Full-only models redraw the retained dashboard with the indicator after their
full-refresh cooldown. After an authenticated reconnect, the receiver reconciles
the last confirmed transaction and restores the original corner if the dashboard
is still current. These indicator changes do not change the dashboard timestamp.
USB diagnostics work while the panel cools down.

The selected display in the admin UI refreshes every two seconds. Bytes sent
counts manager writes on the device protocol stream, including its authentication
messages, after bootstrap. TLS/TCP headers and retransmissions are outside this
counter. Last connected records successful device authentication. Last sent records
the last positive write, which can precede a display acknowledgment. Both
timestamps and counters start fresh when the manager restarts.

**Delete display** closes its sessions and removes its stored enrollment.
The terminal equivalent is `epaperctl device delete ID`. Set up a new display
to enroll the hardware again.

USB diagnostics also show the four most recent connection failures with seconds
since boot. A pin mismatch means the listener presented a different certificate
from the one in the kit. Check the endpoint and the manager's persisted volume.

For unattended installation, `epaperctl flash -port PORT PACKAGE` reports a conflicting binding and stops. Pass `-replace-binding` only if you intend to accept that change. The installer never clears the boot epoch sectors. If USB verification fails, reconnect and inspect before retrying. The Wi-Fi-only option keeps the current binding.

## Change just the panel

Use this release's private setup kit and choose **3** with the replacement panel
disconnected. Select the exact model from the list. The board pauses display writes until its next boot. After the USB receipt, power
down, set the Rev3 selector for the replacement and connect it. The receiver
keeps its Wi-Fi and manager binding. The equivalent CLI command is
`./epaperctl panel -port PORT -model 2.13-v4`. The firmware and setup tool share
the [model table](../internal/panelcatalog/catalog.def). An unknown selection or
unreadable selection record keeps display writes disabled.

For an initial unattended install, pass `-panel MODEL` to `epaperctl flash`.
Omitting it preserves the existing model sector. A blank Rev3 with the new
partition layout waits for a selection. A device still on the old partition
layout keeps the original 7.5 V2 driver after an application-only upgrade.
Install the new release kit once to enable panel switching.
