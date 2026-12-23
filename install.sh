#!/usr/bin/env bash
# Install the `g` CLI from GitHub Releases (https://github.com/ultrasev/g).
# Works on linux/darwin, amd64/arm64. Public repo: no token needed.
#
# Usage:  curl -fsSL https://raw.githubusercontent.com/ultrasev/g/master/install.sh | bash
#         DEST=~/.local/bin ./install.sh        # install elsewhere (default ~/.local/bin)
#         VERSION=v0.2.0  ./install.sh          # pin a version (default: latest)
# Set GITHUB_TOKEN to raise the anonymous API rate limit.
set -euo pipefail

REPO="ultrasev/g"
DEST="${DEST:-$HOME/.local/bin}"
VERSION="${VERSION:-latest}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$OS" in
  linux | darwin) ;;
  *) echo "unsupported OS: $OS" >&2; exit 1 ;;
esac

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH=amd64 ;;
  aarch64 | arm64) ARCH=arm64 ;;
  *) echo "unsupported arch: $ARCH" >&2; exit 1 ;;
esac

# goreleaser names binaries g_<version>_<os>_<arch>, e.g. g_0.2.0_linux_amd64
PATTERN="/g_[^\"]*_${OS}_${ARCH}\""
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

AUTH=()
if [ -n "${GITHUB_TOKEN:-}" ]; then
  AUTH=(-H "Authorization: Bearer $GITHUB_TOKEN")
fi

echo "==> resolving latest release of $REPO"
JSON="$(curl -fsSL ${AUTH[@]+"${AUTH[@]}"} "https://api.github.com/repos/$REPO/releases/$VERSION")"
URLS="$(printf '%s' "$JSON" | grep -oE "\"browser_download_url\": *\"[^\"]+\"")"

url_for() { printf '%s\n' "$URLS" | grep -E "$1\"" | head -n1 | sed -E 's/.*"(https[^"]+)"/\1/'; }

BIN_URL="$(url_for "/g_[^\"]*_${OS}_${ARCH}")"
SUM_URL="$(url_for "/checksums.txt")"
[ -n "$BIN_URL" ] || { echo "no asset matching g_*_${OS}_${ARCH} in release $VERSION" >&2; exit 1; }
[ -n "$SUM_URL" ] || { echo "checksums.txt not found in release $VERSION" >&2; exit 1; }

echo "==> downloading $(basename "$BIN_URL")"
curl -fsSL ${AUTH[@]+"${AUTH[@]}"} -o "$TMP/g" "$BIN_URL"
curl -fsSL ${AUTH[@]+"${AUTH[@]}"} -o "$TMP/checksums.txt" "$SUM_URL"

# verify (linux: sha256sum, macOS: shasum)
EXPECTED="$(awk -v n="$(basename "$BIN_URL")" '$2==n{print $1}' "$TMP/checksums.txt")"
ACTUAL="$(sha256sum "$TMP/g" 2>/dev/null | awk '{print $1}' || shasum -a 256 "$TMP/g" | awk '{print $1}')"
if [ -n "$EXPECTED" ] && [ "$EXPECTED" != "$ACTUAL" ]; then
  echo "checksum mismatch: expected $EXPECTED, got $ACTUAL" >&2
  exit 1
fi
echo "    checksum OK"

mkdir -p "$DEST"
install -m 0755 "$TMP/g" "$DEST/g"
echo "==> installed $DEST/g"
case ":$PATH:" in
  *":$DEST:"*) ;;
  *) echo "note: $DEST is not on your PATH — add it to your shell profile" ;;
esac
"$DEST/g" -version
