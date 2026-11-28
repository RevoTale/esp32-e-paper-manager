# ESP32 e-paper manager

Render a bounded HTML/inline-CSS dashboard in Go and deliver it to an ESP32
Waveshare e-paper board over an authenticated, encrypted Wi-Fi link or USB.

- Go rendering and management; C/ESP-IDF firmware for the ESP32 receiver.
- Images, text and layout resolved on the server; bounded device-side transfers.
- Recovery-aware delivery and configurable normal/urgent full-refresh policy.
- USB provisioning keeps device credentials out of dashboard requests.

## Connect a portable display

1. Start the [single-service Compose file](compose.yaml) with `EPAPER_ADMIN_PASSWORD`. Open the private GUI on port 8080. Enter the host and TCP port the display will reach.
2. Add the display. Save its flash package and private QR card. On the USB host, flash with the release's `epaperctl`.
3. Enter destination Wi-Fi locally on the ESP32 from a phone or USB. The manager can be on another network. Moving the display requires only new Wi-Fi details.
4. Submit HTML through the producer API. In the GUI or CLI, check both the connection and the confirmed frame revision.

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
