#!/usr/bin/env bash
set -euo pipefail
release_dir=$(realpath "${RELEASE_OUTPUT_DIR:-build/release}")
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT
source_url=https://github.com/espressif/esptool/releases/download/v5.1.0
kit() (
  set -eu
  platform=$1 upstream=$2 cli=$3 digest=$4 ext=tar.gz exe=
  if [[ $platform == windows-* ]]; then ext=zip; exe=.exe; fi
  mkdir -p "$stage/$platform/tools"
  cd "$stage/$platform"
  wget -q -O archive "$source_url/esptool-v5.1.0-$upstream.$ext"
  printf '%s  archive\n' "$digest" | sha256sum -c -
  dir=esptool-$upstream
  cmake -E tar xf archive "$dir/esptool$exe" "$dir/LICENSE" "$dir/README.md"
  install -m 0755 "$dir/esptool$exe" "tools/esptool$exe"
  cp "$dir/LICENSE" "$dir/README.md" tools/
  install -m 0755 "$release_dir/epaperctl-$cli$exe" "epaperctl$exe"
  cp "$license" LICENSE
  cmake -E tar cf "$release_dir/epaperctl-$platform.zip" --format=zip -- "epaperctl$exe" tools LICENSE
)
license=$(realpath LICENSE)
kit macos-arm64 macos-arm64 darwin-arm64 5d5aab5b64b10dc5001cfa96b5bfa48393ae561e6d797c41a1fdd3f5d3843d03
kit macos-amd64 macos-amd64 darwin-amd64 c485511e0906cb1e0277c5eecff1c4a77b89d76d0c940b685dc9fce2fad4b242
kit linux-amd64 linux-amd64 linux-amd64 49d572d50f6b1f089d1d81d3bd3bd357fbcc40f4f8fd4874f2dc51ad534abb01
kit linux-arm64 linux-aarch64 linux-arm64 d2b60d4570cd4919b87eddcbeaab2e0411548b5aab865c234aed8ecc8e5403ac
kit windows-amd64 windows-amd64 windows-amd64 f68a8f7728adfc59cd60f9424928199e76eac66372c7bdc23898aa32753a437a
