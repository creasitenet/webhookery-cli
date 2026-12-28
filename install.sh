#!/bin/sh
# Installs the webhookery CLI on macOS and Linux.
#
# The binary comes from the latest GitHub release, and its SHA-256 is checked
# against the checksums published with that release.

set -eu

repo="creasitenet/webhookery-cli"
binary="webhookery"

fail() {
  echo "webhookery: $1" >&2
  exit 1
}

command -v curl >/dev/null 2>&1 || fail "curl is required"
command -v tar >/dev/null 2>&1 || fail "tar is required"

os="$(uname -s)"
arch="$(uname -m)"

case "$os" in
  Darwin) os="darwin" ;;
  Linux) os="linux" ;;
  *) fail "unsupported system: $os" ;;
esac

case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *) fail "unsupported architecture: $arch" ;;
esac

if [ -n "${INSTALL_DIR:-}" ]; then
  install_dir="$INSTALL_DIR"
  mkdir -p "$install_dir"
elif [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
  install_dir="/usr/local/bin"
else
  install_dir="$HOME/.local/bin"
  mkdir -p "$install_dir"
fi

asset="webhookery_${os}_${arch}.tar.gz"
base="https://github.com/$repo/releases/latest/download"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "webhookery: downloading $asset"
curl -fsSL -o "$tmp/$asset" "$base/$asset" || fail "the download failed"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" || fail "the checksums could not be downloaded"

if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$tmp/$asset" | cut -d' ' -f1)"
else
  actual="$(shasum -a 256 "$tmp/$asset" | cut -d' ' -f1)"
fi

expected="$(grep " $asset\$" "$tmp/checksums.txt" | head -n 1 | cut -d' ' -f1)"

[ -n "$expected" ] || fail "the checksum of $asset is not published"
[ "$actual" = "$expected" ] || fail "the checksum of $asset does not match"

tar -xzf "$tmp/$asset" -C "$tmp"
[ -f "$tmp/$binary" ] || fail "the archive does not contain $binary"

chmod +x "$tmp/$binary"
mv "$tmp/$binary" "$install_dir/$binary"

echo "webhookery: installed $install_dir/$binary"
