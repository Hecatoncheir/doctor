#!/bin/bash
set -euo pipefail

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/image"
name="Doctor Desktop.app"
app="$stage/image/$name"
ditto "desktop/build/macos/Build/Products/Release/$name" "$app"
bin="$app/Contents/MacOS"
lipo -create dist/doctor-darwin-{amd64,arm64} -output "$bin/doctor"
chmod +x "$bin/doctor"
for exe in "$bin/doctor" "$bin/Doctor Desktop" "$app/Contents/Frameworks/App.framework/App" "$app/Contents/Frameworks/FlutterMacOS.framework/FlutterMacOS"; do
  lipo "$exe" -verify_arch x86_64 arm64
done
codesign --force --sign - "$bin/doctor"
codesign --force --deep --sign - "$app"
ln -s /Applications "$stage/image/Applications"
dmg="dist/Doctor-Desktop-$VERSION-macos-universal.dmg"
hdiutil create -quiet -volname "Doctor Desktop" -srcfolder "$stage/image" -format UDZO "$dmg"
hdiutil verify "$dmg"
mount="$stage/mount"
hdiutil attach -nobrowse -readonly -mountpoint "$mount" "$dmg"
trap 'hdiutil detach "$mount" && rm -rf "$stage"' EXIT
codesign --verify --deep --strict --all-architectures "$mount/$name"
test "$("$mount/$name/Contents/MacOS/doctor" version)" = "doctor $VERSION"
test -x "$mount/$name/Contents/MacOS/Doctor Desktop"
