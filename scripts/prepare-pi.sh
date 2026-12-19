#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
VERSION=0.84.2
case "$(uname -m)" in
 arm64) ARCH=arm64; SHA=c996e888b7f7dce44bcf24f69176ac646c44139d3916bd49a6b28e5a8c5e3a65 ;;
 x86_64) ARCH=x64; SHA=808cf02a93cd601d3ea05d47dc15c45074b120ac81decc8644cd3e40a35824e6 ;;
 *) echo 'Unsupported architecture' >&2; exit 1 ;;
esac
CACHE=".cache/pi-$VERSION-$ARCH"
if [ "${FAYLUM_VERIFY_RUNTIME:-0}" != 1 ] && [ -x "$CACHE/pi" ] && [ "$(cat "$CACHE/.verified" 2>/dev/null || true)" = "$SHA" ]; then exit 0; fi
mkdir -p .cache
TEMP=$(mktemp -d .cache/pi-download.XXXXXX)
trap 'rm -rf "$TEMP"' EXIT
curl --fail --location --retry 3 "https://github.com/earendil-works/pi/releases/download/v$VERSION/pi-darwin-$ARCH.tar.gz" -o "$TEMP/pi.tar.gz"
printf '%s  %s\n' "$SHA" "$TEMP/pi.tar.gz" | shasum -a 256 -c -
mkdir -p "$TEMP/unpacked"
tar -xzf "$TEMP/pi.tar.gz" -C "$TEMP/unpacked"
# Release archives contain a single pi/ directory.
rm -rf "$CACHE"
mv "$TEMP/unpacked/pi" "$CACHE"
printf '%s' "$SHA" > "$CACHE/.verified"
"$CACHE/pi" --version
