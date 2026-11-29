# Set up a portable 7.5-inch ESP32 screen

Use the version-matched manager, operator CLI and Waveshare ESP32 e-Paper
Driver Board Rev3 with the monochrome 800×480 V2 panel.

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
4. Choose your OS in the admin page. Extract the personalized ZIP, connect USB and open a terminal in that folder. Run `./epaperctl setup` or, on Windows, `.\epaperctl.exe setup`. The setup command uses the bundled esptool. Select the port and confirm before writing.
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
