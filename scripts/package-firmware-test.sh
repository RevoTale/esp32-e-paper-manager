#!/usr/bin/env bash
set -euo pipefail
fixture=$(mktemp -d)
trap 'rm -r -- "$fixture"' EXIT
mkdir -p "$fixture/source/bootloader" "$fixture/source/partition_table"
printf boot > "$fixture/source/bootloader/bootloader.bin"
printf table > "$fixture/source/partition_table/partition-table.bin"
printf 'not-a-real-firmware\n' > "$fixture/source/epaper_receiver.bin"
printf 'CONFIG_EP_EXPERIMENTAL_PARTIAL=y\n' > "$fixture/source/sdkconfig"
printf 'must-not-leak\n' > "$fixture/source/enrollment.json"
export FIRMWARE_BUILD_DIR="$fixture/source" RELEASE_OUTPUT_DIR="$fixture/out"
export RELEASE_COMMIT=0123456789012345678901234567890123456789
bash scripts/package-firmware.sh
(cd "$fixture/out" && sha256sum --check SHA256SUMS)
mkdir "$fixture/unpacked"
tar -xzf "$fixture/out/epaper-esp32-7in5-v2.tar.gz" -C "$fixture/unpacked"
(cd "$fixture/unpacked" && sha256sum --check SHA256SUMS)
test "$(find "$fixture/unpacked" -type f | wc -l)" -eq 8
cmp firmware/esp32/WAVESHARE-NOTICE "$fixture/unpacked/WAVESHARE-NOTICE"
test ! -e "$fixture/unpacked/enrollment.json"
cmp "$fixture/source/epaper_receiver.bin" "$fixture/unpacked/firmware.bin"
if bash scripts/package-firmware.sh; then exit 1; fi # no asset overwrite
export RELEASE_OUTPUT_DIR="$fixture/rejected"
printf 'CONFIG_EP_EXPERIMENTAL_PARTIAL=n\n' > "$fixture/source/sdkconfig"
if bash scripts/package-firmware.sh; then exit 1; fi # wrong capability
printf 'CONFIG_EP_EXPERIMENTAL_PARTIAL=y\n' > "$fixture/source/sdkconfig"
truncate -s $((0x3e0001)) "$fixture/source/epaper_receiver.bin"
if bash scripts/package-firmware.sh; then exit 1; fi # credential overlap

export RELEASE_OUTPUT_DIR="$fixture/out" RUNTIME_FIRMWARE_DIR="$fixture/runtime"
release="$RELEASE_OUTPUT_DIR"
cp "$release/SHA256SUMS" "$fixture/firmware-checksums"
for platform in macos-arm64 macos-amd64 linux-amd64 linux-arm64 windows-amd64; do
  printf 'generic fixture for %s\n' "$platform" > "$release/epaperctl-$platform.zip"
done
(cd "$release" && cat "$fixture/firmware-checksums" > SHA256SUMS && sha256sum epaperctl-*.zip >> SHA256SUMS)
bash scripts/stage-runtime-firmware.sh
test "$(find "$RUNTIME_FIRMWARE_DIR" -type f | wc -l)" -eq 5
test "$(wc -l < "$RUNTIME_FIRMWARE_DIR/KIT_SHA256SUMS")" -eq 5
(cd "$release" && sha256sum --check "$RUNTIME_FIRMWARE_DIR/KIT_SHA256SUMS")
cmp "$fixture/unpacked/firmware.bin" "$RUNTIME_FIRMWARE_DIR/firmware.bin"
cp "$release/SHA256SUMS" "$fixture/operator-checksums"
sed '/epaperctl-windows-amd64\.zip$/d' "$fixture/operator-checksums" > "$release/SHA256SUMS"
if bash scripts/stage-runtime-firmware.sh; then exit 1; fi # missing digest
cat "$fixture/operator-checksums" > "$release/SHA256SUMS"
grep 'epaperctl-windows-amd64\.zip$' "$fixture/operator-checksums" >> "$release/SHA256SUMS"
if bash scripts/stage-runtime-firmware.sh; then exit 1; fi # duplicate digest
