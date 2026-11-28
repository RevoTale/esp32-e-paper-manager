#!/usr/bin/env bash
set -euo pipefail
release_dir=${RELEASE_OUTPUT_DIR:-build/release}
: "${RELEASE_COMMIT:?expected source commit}"
test "$(cat "$release_dir/COMMIT")" = "$RELEASE_COMMIT"
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64; do
  os=${target%/*}
  arch=${target#*/}
  name="epaperctl-$os-$arch"
  if [[ "$os" == windows ]]; then name+=.exe; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -o "$release_dir/$name" ./cmd/epaperctl
done
install -m 0644 compose.yaml "$release_dir/compose.yaml"
(cd "$release_dir" && sha256sum epaper-esp32-7in5-v2.tar.gz COMMIT compose.yaml epaperctl-* > SHA256SUMS)
