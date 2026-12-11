#!/usr/bin/env bash
set -euo pipefail
# Only this configuration is distributed. Full-only remains a development test.
source_dir=${FIRMWARE_BUILD_DIR:-firmware/esp32/build-partial}
output_dir=${RELEASE_OUTPUT_DIR:-build/release}
: "${RELEASE_COMMIT:?RELEASE_COMMIT must identify the checked source}"
[[ "$RELEASE_COMMIT" =~ ^[0-9a-f]{40}$ ]]
grep -qx 'CONFIG_EP_EXPERIMENTAL_PARTIAL=y' "$source_dir/sdkconfig"
test "$(stat -c %s "$source_dir/epaper_receiver.bin")" -le $((0x3e0000))
test -s "$source_dir/epaper_receiver.bin"
test ! -e "$output_dir/epaper-esp32-7in5-v2.tar.gz"
mkdir -p "$output_dir"
stage=$(mktemp -d)
trap 'rm -r -- "$stage"' EXIT
cp "$source_dir/epaper_receiver.bin" "$stage/firmware.bin"
install -m 0644 "$source_dir/bootloader/bootloader.bin" "$stage/bootloader.bin"
install -m 0644 "$source_dir/partition_table/partition-table.bin" "$stage/partition-table.bin"
test -s "$stage/bootloader.bin"
test "$(stat -c %s "$stage/bootloader.bin")" -le 28672
test -s "$stage/partition-table.bin"
test "$(stat -c %s "$stage/partition-table.bin")" -le 4096
cp docs/firmware-release.md "$stage/README.md"
cp LICENSE "$stage/LICENSE"
cp firmware/esp32/WAVESHARE-NOTICE "$stage/WAVESHARE-NOTICE"
printf '%s\n' "$RELEASE_COMMIT" > "$stage/COMMIT"
# Public build inputs only: never package credential sectors, ELF, sdkconfig,
# a padded flash image, enrollment files, or a private build directory.
(cd "$stage" && sha256sum bootloader.bin partition-table.bin firmware.bin README.md LICENSE WAVESHARE-NOTICE COMMIT > SHA256SUMS)
tar -C "$stage" -czf "$output_dir/epaper-esp32-7in5-v2.tar.gz" \
  bootloader.bin partition-table.bin firmware.bin README.md LICENSE WAVESHARE-NOTICE COMMIT SHA256SUMS
cp "$stage/COMMIT" "$output_dir/COMMIT"
(cd "$output_dir" && sha256sum epaper-esp32-7in5-v2.tar.gz COMMIT > SHA256SUMS)
