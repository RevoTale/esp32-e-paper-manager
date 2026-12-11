# Waveshare ESP32 Driver Board Rev3 firmware update

One release contains one full/partial-capable ESP32 application and the manager
container with the same version tag. The internal `build-partial` name is a
development detail, not a second firmware product. Setup selects a [monochrome panel profile](monochrome-profiles.md) on the Rev3 board. The release archive retains its original filename for existing download scripts.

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
`0x3fc000..0x3fffff` and NVS are not included. The new panel selection has a dedicated 4 KiB sector at `0x3f1000`. An
application-only update on the old partition table retains the original 7.5 V2
profile. Use the matching private kit once to install the new table. Subsequent
panel changes use USB setup option 3. The portable manager uses partial updates
on the region-capable 7.5 V2 when the changed area fits its budget. Other
profiles use full updates. Unchanged content stays still.

The user accepted the working prototype on October1. The interrupted soak test
is not continuous endurance acceptance; see `docs/partial-candidate-20261001.md`.
Release automation does not establish panel lifetime, power or fault-recovery
qualification.

Source and dependency license notices accompany the tagged repository/SDK;
the bundled project MIT license does not replace upstream component licenses.
