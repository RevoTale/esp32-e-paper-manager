# ESP32 e-paper manager

Show a task list or HTML dashboard on a Waveshare ESP32 Rev3 with a supported monochrome Waveshare panel. Your manager runs in Docker. The screen connects to it over Wi-Fi.

## Set up your screen

1. Start the [Compose service](compose.yaml) with a private `EPAPER_ADMIN_PASSWORD`. Open the admin page, sign in as `admin`, and enter the address the screen can reach.
2. Add your display. Choose your computer's platform and download **one private setup ZIP**. Extract it and connect the ESP32 with a USB data cable.
3. Open a terminal in the extracted folder. Run **`./epaperctl setup`** on macOS or Linux, or **`.\epaperctl.exe setup`** in Windows PowerShell. The official Espressif flasher is included.
4. Choose **1**, pick the USB port and select the exact panel model and revision printed on its label. If the kit and the saved binding differ, review the displayed identities and confirm the switch. Then enter the Wi-Fi name and password. The password stays local and is sent to the board over USB.
5. Wait for **Authenticated manager connection confirmed**. The web admin shows the confirmed frame number once your first dashboard arrives.

A healthy, unchanged dashboard can stay on screen for days. The manager checks the connection independently of refresh. A confirmed outage adds an offline indicator to the last dashboard. See the [panel catalog and hardware verification status](docs/monochrome-profiles.md).

**Changing panels?** Use USB setup option **3** to save the new model without reinstalling firmware or Wi-Fi credentials. Power down before connecting the replacement panel and check its Rev3 selector setting.

**Moving the screen?** Connect USB, run the same command and choose **2**. This changes only Wi-Fi. Keep the ZIP private and enroll within 24 hours. For phone setup, save the optional setup card in the admin page.

See [portable setup](docs/portable-setup.md) and the [upgrade from v0.3.0](docs/simple-setup.md#upgrade-a-v030-mobile-installation).

## Developer setup

Pushes to main publish versioned firmware and manager images after CI passes.
The [Go client library](docs/go-client.md) uses the same version tag.
See [automatic releases](docs/releasing.md) and
[firmware update instructions](docs/firmware-release.md).

1. Open the repository in its Dev Container.
2. Run `make quality` to test Go, native C, Go/C interoperability and TinyGo
   compatibility, then build the ESP32 firmware and Linux manager.
3. Follow the [receiver guide](firmware/esp32/README.md) for hardware and USB
   provisioning. Do not overwrite an existing enrollment or flash partition.
   To move a configured ESP32 to a different server, use the
   [USB `set-manager` command](firmware/esp32/README.md#move-an-enrolled-receiver-to-another-manager)
   with compatible firmware. The same enrollment file works on the new server.
4. Use the [portable Compose setup](docs/portable-setup.md) and [screen API guide](docs/screen-api.md) to submit a dashboard. For an existing v0.3.0 installation, see the [upgrade procedure](docs/simple-setup.md#upgrade-a-v030-mobile-installation).

The current HTML API is for trusted producers and is loopback-only. E-paper
refresh completion in logs is not a substitute for visually checking a frame.

See [documentation](docs/README.md) for supported properties, protocol,
security boundaries, source references and known limitations.

If setup reports **Wi-Fi connected** while the manager shows **Awaiting enrollment**,
run `./epaperctl diagnose -port PORT` from the kit. Match the reported stage to
the [connection troubleshooting guide](docs/portable-setup.md#wi-fi-connected-but-enrollment-is-pending).
