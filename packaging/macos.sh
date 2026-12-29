#!/bin/bash
set -euo pipefail

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/app"
app="$stage/app/doctor"
lipo -create dist/doctor-darwin-{amd64,arm64} -output "$app"
lipo "$app" -verify_arch x86_64 arm64
chmod +x "$app"
codesign --force --sign - "$app"
codesign --verify --all-architectures "$app"
install -m 755 packaging/install.sh "$stage/app/Install Doctor.command"

dmg="dist/Doctor-$VERSION-macos-universal.dmg"
hdiutil create -quiet -volname Doctor -srcfolder "$stage/app" -format UDZO "$dmg"
hdiutil verify "$dmg"
mount="$stage/mount"
hdiutil attach -nobrowse -readonly -mountpoint "$mount" "$dmg"
trap 'hdiutil detach "$mount" && rm -rf "$stage"' EXIT
export HOME="$stage/home"
"$mount/Install Doctor.command"
cmp "$HOME/.local/bin/doctor" "$app"
test "$("$HOME/.local/bin/doctor" version)" = "doctor $VERSION"
"$HOME/.local/bin/doctor" list --json
