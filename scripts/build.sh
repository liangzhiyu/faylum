#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
# Always assemble from an empty staging directory, never reuse an installed app.
mkdir -p dist
STAGE=$(mktemp -d dist/.build.XXXXXX)
trap 'rm -rf "$STAGE"' EXIT
APP="$STAGE/Faylum.app"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
./scripts/prepare-pi.sh
./scripts/prepare-icon.sh "$APP/Contents/Resources/Faylum.icns"
case "$(uname -m)" in arm64) ARCH=arm64 ;; x86_64) ARCH=x64 ;; esac
CACHE=".cache/pi-0.84.2-$ARCH"
mkdir -p "$APP/Contents/Resources/pi" "$APP/Contents/Resources/extensions"
# Explicit runtime allowlist. No cache markers, docs, examples or user state.
for ITEM in pi package.json photon_rs_bg.wasm native theme assets export-html; do
 cp -R "$CACHE/$ITEM" "$APP/Contents/Resources/pi/"
done
# The Bun standalone runtime loads the native binding beside clipboard/index.js.
MODULES=node_modules/@mariozechner
CLIPBOARD="$APP/Contents/Resources/pi/$MODULES/clipboard"
mkdir -p "$CLIPBOARD"
cp "$CACHE/$MODULES/clipboard/index.js" "$CACHE/$MODULES/clipboard/package.json" \
   "$CACHE/$MODULES/clipboard-darwin-$ARCH/clipboard.darwin-$ARCH.node" "$CLIPBOARD/"
for EXTENSION in tavily codex-auth pi-settings; do
 mkdir -p "$APP/Contents/Resources/extensions/$EXTENSION"
 cp "extensions/$EXTENSION/index.ts" "$APP/Contents/Resources/extensions/$EXTENSION/"
done
cp -R extensions/preinstalled "$APP/Contents/Resources/extensions/preinstalled"
CGO_ENABLED=0 go build -trimpath -tags mygo_noinspector -ldflags='-s -w -X github.com/egoist/mygo.production=1' -o "$APP/Contents/MacOS/Faylum" ./cmd/faylum
cat > "$APP/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"><plist version="1.0"><dict><key>CFBundleName</key><string>Faylum</string><key>CFBundleDisplayName</key><string>Faylum</string><key>CFBundleIdentifier</key><string>dev.faylum.app</string><key>CFBundleIconFile</key><string>Faylum.icns</string><key>CFBundleExecutable</key><string>Faylum</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>0.1.0</string><key>CFBundleVersion</key><string>1</string><key>LSMinimumSystemVersion</key><string>13.0</string><key>LSUIElement</key><true/><key>NSHighResolutionCapable</key><true/></dict></plist>
PLIST
cp -R licenses "$APP/Contents/Resources/licenses"
python3 scripts/check-release.py "$APP"
# Release signing/notarization is exclusively performed by release-macos.sh.
codesign --force --sign - "$APP/Contents/Resources/pi/pi"
codesign --force --sign - "$APP"
codesign --verify --deep --strict "$APP"
# Retain the previous artifact until the staged build has passed validation.
if [ -d dist/Faylum.app ]; then
 rm -rf dist/Faylum.app.previous
 mv dist/Faylum.app dist/Faylum.app.previous
fi
if ! mv "$APP" dist/Faylum.app; then
 if [ -d dist/Faylum.app.previous ]; then mv dist/Faylum.app.previous dist/Faylum.app; fi
 exit 1
fi
rm -rf dist/Faylum.app.previous
printf '%s\n' "Built development artifact: $(pwd)/dist/Faylum.app (not for public distribution)"
