#!/bin/sh
# Package the local ad-hoc build for testing. Public releases use release-macos.sh.
set -eu
cd "$(dirname "$0")/.."
APP=dist/Faylum.app
codesign --verify --deep --strict "$APP"
python3 -B scripts/check-release.py "$APP"
VERSION=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' "$APP/Contents/Info.plist")
ARCH=$(uname -m)
mkdir -p dist/packages
STAGE=$(mktemp -d dist/.package.XXXXXX)
trap 'rm -rf "$STAGE"' EXIT
mkdir "$STAGE/volume"
ditto "$APP" "$STAGE/volume/Faylum.app"
ln -s /Applications "$STAGE/volume/Applications"
NAME="Faylum-$VERSION-macos-$ARCH-dev.dmg"
hdiutil create -volname Faylum -srcfolder "$STAGE/volume" -format ULMO "$STAGE/$NAME"
hdiutil verify "$STAGE/$NAME"
(cd "$STAGE" && shasum -a 256 "$NAME" > "$NAME.sha256")
mv -f "$STAGE/$NAME" "$STAGE/$NAME.sha256" dist/packages/
printf '%s\n' "Development package (not notarized): dist/packages/$NAME"
