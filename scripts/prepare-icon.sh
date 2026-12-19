#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
OUTPUT=${1:-dist/Faylum.icns}
mkdir -p "$(dirname "$OUTPUT")"
ICONSET=$(mktemp -d "${TMPDIR:-/tmp}/faylum-icon.XXXXXX")
trap 'rm -rf "$ICONSET"' EXIT
mkdir "$ICONSET/Faylum.iconset"
swift scripts/normalize-icon.swift assets/app-icon.png "$ICONSET/normalized.png"
for SIZE in 16 32 128 256 512; do
 sips -z "$SIZE" "$SIZE" "$ICONSET/normalized.png" --out "$ICONSET/Faylum.iconset/icon_${SIZE}x${SIZE}.png" >/dev/null
 DOUBLE=$((SIZE * 2))
 sips -z "$DOUBLE" "$DOUBLE" "$ICONSET/normalized.png" --out "$ICONSET/Faylum.iconset/icon_${SIZE}x${SIZE}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET/Faylum.iconset" -o "$OUTPUT"
