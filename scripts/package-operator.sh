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
# Quality packages before versioning. Publication tags the image with this commit.
[[ "$RELEASE_COMMIT" =~ ^[0-9a-f]{40}$ ]]
image=ghcr.io/revotale/esp32-e-paper-manager
sed -E "s|$image:v[0-9]+[.][0-9]+[.][0-9]+}|$image:sha-$RELEASE_COMMIT}|" compose.yaml > "$release_dir/compose.yaml"
grep -Fqx '    image: ${EPAPER_IMAGE:-'"$image:sha-$RELEASE_COMMIT"'}' "$release_dir/compose.yaml"
bash scripts/package-mac-kit.sh
bash scripts/package-platform-kits.sh
(cd "$release_dir" && sha256sum epaper-esp32-7in5-v2.tar.gz COMMIT compose.yaml epaperctl-* > SHA256SUMS)
