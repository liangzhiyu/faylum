#!/bin/sh
# Creates a public release only after Developer ID signing and Apple notarization.
set -eu
cd "$(dirname "$0")/.."
: "${FAYLUM_SIGN_IDENTITY:?Set FAYLUM_SIGN_IDENTITY to a Developer ID Application identity}"
: "${FAYLUM_NOTARY_PROFILE:?Set FAYLUM_NOTARY_PROFILE to a notarytool keychain profile}"
: "${FAYLUM_VERSION:?Set FAYLUM_VERSION (for example 0.1.0)}"
case "$FAYLUM_SIGN_IDENTITY" in 'Developer ID Application: '*) ;; *) echo 'Developer ID Application signing is required' >&2; exit 1;; esac
printf '%s' "$FAYLUM_VERSION" | /usr/bin/grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || { echo 'Invalid version' >&2; exit 1; }
security find-identity -v -p codesigning | /usr/bin/grep -F -- "$FAYLUM_SIGN_IDENTITY" >/dev/null || { echo 'Signing identity unavailable' >&2; exit 1; }
go test ./...
python3 scripts/check-release-test.py
FAYLUM_VERIFY_RUNTIME=1 ./scripts/build.sh
mkdir -p dist/releases
STAGE=$(mktemp -d dist/.release.XXXXXX)
trap 'rm -rf "$STAGE"' EXIT
APP="$STAGE/Faylum.app"
ditto dist/Faylum.app "$APP"
/usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString $FAYLUM_VERSION" "$APP/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleVersion $FAYLUM_VERSION" "$APP/Contents/Info.plist"
# Native pi libraries must use the same identity under Hardened Runtime.
find "$APP/Contents/Resources/pi" -type f \( -name '*.node' -o -name '*.dylib' \) -exec codesign --force --timestamp --options runtime --sign "$FAYLUM_SIGN_IDENTITY" '{}' \;
codesign --force --timestamp --options runtime --entitlements scripts/runtime-entitlements.plist --sign "$FAYLUM_SIGN_IDENTITY" "$APP/Contents/Resources/pi/pi"
codesign --force --timestamp --options runtime --entitlements scripts/runtime-entitlements.plist --sign "$FAYLUM_SIGN_IDENTITY" "$APP"
codesign --verify --deep --strict --verbose=2 "$APP"
python3 scripts/check-release.py "$APP"
ditto -c -k --keepParent "$APP" "$STAGE/submission.zip"
xcrun notarytool submit "$STAGE/submission.zip" --keychain-profile "$FAYLUM_NOTARY_PROFILE" --wait
xcrun stapler staple "$APP"
xcrun stapler validate "$APP"
spctl --assess --type execute --verbose=2 "$APP"
ARCH=$(uname -m)
NAME="Faylum-$FAYLUM_VERSION-macos-$ARCH.zip"
ditto -c -k --keepParent "$APP" "$STAGE/$NAME"
# Only expose the release artifact after every gate has passed.
mv "$STAGE/$NAME" "dist/releases/$NAME"
(cd dist/releases && shasum -a 256 "$NAME" > "$NAME.sha256")
printf '%s\n' "Verified release: dist/releases/$NAME"
