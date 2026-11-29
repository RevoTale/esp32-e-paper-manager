#!/usr/bin/env bash
set -euo pipefail
: "${RELEASE_COMMIT:?expected source commit}"
release_dir=${RELEASE_OUTPUT_DIR:-build/release}
dest=${RUNTIME_FIRMWARE_DIR:-build/runtime-firmware}
(cd "$release_dir" && sha256sum --check SHA256SUMS)
test "$(cat "$release_dir/COMMIT")" = "$RELEASE_COMMIT"
stage=$(mktemp -d)
trap 'rm -r -- "$stage"' EXIT
tar -xzf "$release_dir/epaper-esp32-7in5-v2.tar.gz" -C "$stage" -- bootloader.bin partition-table.bin firmware.bin README.md LICENSE COMMIT SHA256SUMS
(cd "$stage" && sha256sum --check SHA256SUMS)
cmp "$release_dir/COMMIT" "$stage/COMMIT"
mkdir -p "$dest"
install -m 0644 "$stage/bootloader.bin" "$stage/partition-table.bin" "$stage/firmware.bin" "$dest/"
for platform in macos-arm64 macos-amd64 linux-amd64 linux-arm64 windows-amd64; do
  install -m 0644 "$release_dir/epaperctl-$platform.zip" "$dest/"
done
