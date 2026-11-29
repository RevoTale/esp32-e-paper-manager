#!/usr/bin/env bash
set -euo pipefail
release_dir=${RELEASE_OUTPUT_DIR:-build/release}
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT

for arch in arm64 amd64; do
  case "$arch" in
    arm64) digest=5d5aab5b64b10dc5001cfa96b5bfa48393ae561e6d797c41a1fdd3f5d3843d03 ;;
    amd64) digest=c485511e0906cb1e0277c5eecff1c4a77b89d76d0c940b685dc9fce2fad4b242 ;;
  esac
  kit="epaperctl-macos-$arch"
  upstream="esptool-macos-$arch"
  mkdir -p "$stage/$kit/bin"
  wget -q -O "$stage/tool.tgz" "https://github.com/espressif/esptool/releases/download/v5.1.0/esptool-v5.1.0-macos-$arch.tar.gz"
  printf '%s  %s\n' "$digest" "$stage/tool.tgz" | sha256sum -c -
  tar -xzf "$stage/tool.tgz" -C "$stage/$kit/bin" --strip-components=1 \
    "$upstream/esptool" "$upstream/LICENSE" "$upstream/README.md"
  install -m 0755 "$release_dir/epaperctl-darwin-$arch" "$stage/$kit/bin/epaperctl"
  install -m 0644 LICENSE "$stage/$kit/LICENSE"
  cat > "$stage/$kit/epaperctl" <<'LAUNCH'
#!/bin/sh
set -eu
bin=$(CDPATH= cd -- "$(dirname -- "$0")/bin" && pwd)
export PATH="$bin:${PATH:-/usr/bin:/bin}"
exec "$bin/epaperctl" "$@"
LAUNCH
  chmod 0755 "$stage/$kit/epaperctl"
  tar -czf "$release_dir/$kit.tar.gz" -C "$stage" "$kit"
done
