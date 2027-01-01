#!/bin/bash
set -euo pipefail

[[ $(uname -m) == x86_64 ]] || { echo "Для Doctor Desktop нужен Linux x86-64" >&2; exit 1; }
base="$HOME/.local/opt"
menu="$HOME/.local/share/applications"
app="$base/doctor-desktop"
mkdir -p "$base" "$menu"
stage=$(mktemp -d "$base/.doctor-XXXXXXXX")
trap 'rm -rf "$stage"' EXIT
cp -a bundle "$stage/app"
if [[ -e "$app" ]]; then
    [[ -f "$app/doctor_desktop" && -f "$app/doctor" && ! -L "$app" ]] || exit 1
    mv "$app" "$stage/previous"
fi
if ! mv "$stage/app" "$app"; then
    if [[ -d "$stage/previous" ]]; then mv "$stage/previous" "$app"; fi
    exit 1
fi
# Запуск через HOME позволяет использовать пути с пробелами и специальными символами.
cat > "$menu/doctor-desktop.desktop" <<'ENTRY'
[Desktop Entry]
Type=Application
Name=Doctor Desktop
Exec=/bin/sh -c "exec \\"\\$HOME/.local/opt/doctor-desktop/doctor_desktop\\""
Icon=doctor-desktop
Terminal=false
Categories=System;Monitor;
ENTRY
install -Dm644 logo.svg "$HOME/.local/share/icons/hicolor/scalable/apps/doctor-desktop.svg"
echo "Doctor Desktop установлен в $app"
