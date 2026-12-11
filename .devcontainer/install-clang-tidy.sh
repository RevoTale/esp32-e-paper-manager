#!/usr/bin/env bash
set -euo pipefail

# Official LLVM 23.1.7 release assets; SHA-256 from the upstream release API.
version=23.1.7
case "$(uname -m)" in
  x86_64) arch=X64; digest=18d3b71c62d87d2593e10fb8043b2c7484f3467fd2628c0055ff4629bfe48d78 ;;
  aarch64) arch=ARM64; digest=66cef051e42dd9b131130495079886549a51c6c03766636a7ec3d505c04ff153 ;;
  *) echo "The pinned clang-tidy requires x86_64 or aarch64." >&2; exit 1 ;;
esac
asset="LLVM-$version-Linux-$arch"
archive="$asset.tar.xz"
destination="/opt/epaper-llvm/$version"
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT

wget --quiet --timeout=30 --tries=3 -O "$stage/$archive" \
  "https://github.com/llvm/llvm-project/releases/download/llvmorg-$version/$archive"
printf '%s  %s\n' "$digest" "$stage/$archive" | sha256sum --check
mkdir -p "$destination"
tar -xJf "$stage/$archive" -C "$destination" --strip-components=1 \
  "$asset/bin/clang-tidy" "$asset/lib/clang"
"$destination/bin/clang-tidy" --version | grep -F "LLVM version $version"
ln -sfn "$destination/bin/clang-tidy" /usr/local/bin/clang-tidy-23
