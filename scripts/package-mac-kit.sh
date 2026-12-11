#!/usr/bin/env bash
set -euo pipefail
release_dir=${RELEASE_OUTPUT_DIR:-build/release}
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT

for arch in arm64 amd64; do
  case "$arch" in
    arm64) digest=91ed98320f1f591ba9c2895bf3b85bdda1a64542447fc314547dbd67cd43623c ;;
    amd64) digest=a4774eb68d458e8159e3035fd0c4a18542b7fca5bd06482cf258b33f587a77a9 ;;
  esac
  kit="epaperctl-macos-$arch"
  upstream="esptool-macos-$arch"
  mkdir -p "$stage/$kit/bin"
  wget -q -O "$stage/tool.tgz" "https://github.com/espressif/esptool/releases/download/v5.7.0/esptool-v5.7.0-macos-$arch.tar.gz"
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
