#!/bin/bash
set -euo pipefail

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/app"
cp -a desktop/build/linux/x64/release/bundle "$stage/app/"
install -m 755 dist/doctor-linux-amd64 "$stage/app/bundle/doctor"
install -m 755 packaging/desktop-install.sh "$stage/app/install.sh"
cp desktop/assets/logo.svg "$stage/app/"
file="dist/Doctor-Desktop-$VERSION-linux-amd64.run"
makeself --quiet --nox11 --sha256 "$stage/app" "$file" "Doctor Desktop $VERSION" ./install.sh
sh "$file" --check
export HOME="$stage/test home"
export XDG_RUNTIME_DIR="$stage/runtime"
mkdir -m 700 "$XDG_RUNTIME_DIR"
sh "$file" --quiet
app="$HOME/.local/opt/doctor-desktop"
cmp "$app/doctor" dist/doctor-linux-amd64
test "$("$app/doctor" version)" = "doctor $VERSION"
test -x "$app/doctor_desktop"
desktop-file-validate "$HOME/.local/share/applications/doctor-desktop.desktop"
xvfb-run -a bash -ec '
 "$HOME/.local/opt/doctor-desktop/doctor_desktop" &
 pid=$!
 trap "kill $pid" EXIT
 sleep 6
 pgrep -P "$pid" -x doctor
'
