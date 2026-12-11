#!/usr/bin/env bash
set -euo pipefail
release_dir=$(realpath "${RELEASE_OUTPUT_DIR:-build/release}")
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT
source_url=https://github.com/espressif/esptool/releases/download/v5.7.0
kit() (
  set -eu
  platform=$1 upstream=$2 cli=$3 digest=$4 ext=tar.gz exe=
  if [[ $platform == windows-* ]]; then ext=zip; exe=.exe; fi
  mkdir -p "$stage/$platform/tools"
  cd "$stage/$platform"
  wget -q -O archive "$source_url/esptool-v5.7.0-$upstream.$ext"
  printf '%s  archive\n' "$digest" | sha256sum -c -
  dir=esptool-$upstream
  cmake -E tar xf archive "$dir/esptool$exe" "$dir/LICENSE" "$dir/README.md"
  install -m 0755 "$dir/esptool$exe" "tools/esptool$exe"
  cp "$dir/LICENSE" "$dir/README.md" tools/
  install -m 0755 "$release_dir/epaperctl-$cli$exe" "epaperctl$exe"
  cp "$license" LICENSE
  cp "$waveshare_notice" WAVESHARE-NOTICE
  cmake -E tar cf "$release_dir/epaperctl-$platform.zip" --format=zip -- "epaperctl$exe" tools LICENSE WAVESHARE-NOTICE
)
license=$(realpath LICENSE)
waveshare_notice=$(realpath firmware/esp32/WAVESHARE-NOTICE)
kit macos-arm64 macos-arm64 darwin-arm64 91ed98320f1f591ba9c2895bf3b85bdda1a64542447fc314547dbd67cd43623c
kit macos-amd64 macos-amd64 darwin-amd64 a4774eb68d458e8159e3035fd0c4a18542b7fca5bd06482cf258b33f587a77a9
kit linux-amd64 linux-amd64 linux-amd64 f35ac7ab299b1fcdcf2a583ef447705dcc2409c48ecf34178bb30587253b042b
kit linux-arm64 linux-aarch64 linux-arm64 fdfca2b662987d76c0c22acee8ef0f07cb57e2e3a54d374cf17409bc14778e07
kit windows-amd64 windows-amd64 windows-amd64 c97911246149141eab535b3a6dd5367cd3c16ba17098bce27ac6af780708c9e9
