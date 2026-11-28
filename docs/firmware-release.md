# ESP32 7.5-inch V2 application update

One release contains one full/partial-capable ESP32 application and the manager
container with the same version tag. The internal `build-partial` name is a
development detail, not a second firmware product. This targets the verified
ESP32 e-Paper Driver Board Rev3 and monochrome 800x480 panel only.

For first installation, obtain the personalized ZIP from your manager and use
the matching epaperctl. The public release archive contains the common
application, bootloader and partition table. It carries no device identity.
The steps below update only the application on an already compatible layout.

1. Verify the downloaded archive against the release `SHA256SUMS`.
2. Extract it; verify its internal `SHA256SUMS` before flashing.
3. Stop the manager/serial clients. Use the project's approved flasher to write
   **only `firmware.bin` at `0x10000`**. Verify the write using that flasher.
4. Restart the matching manager and confirm capabilities, then visible output.

Never use erase-all or a padded whole-flash image. Provisioning/epoch state at
`0x3fc000..0x3fffff` and NVS are not included. Partial remains an explicit
manager opt-in (`serve -experimental-partial`, or `-refresh-policy -experimental-partial` in the legacy mode); full-only operation
uses the same application. Keep the consecutive-partial and periodic-full rules.

The user accepted the working prototype on October1. The interrupted soak test
is not continuous endurance acceptance; see `docs/partial-candidate-20261001.md`.
Release automation does not establish panel lifetime, power or fault-recovery
qualification.

Source and dependency license notices accompany the tagged repository/SDK;
the bundled project MIT license does not replace upstream component licenses.
