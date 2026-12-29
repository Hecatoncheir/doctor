#!/bin/sh
set -eu

case "$(uname -s)/$(uname -m)/${1:-universal}" in
    Linux/x86_64/amd64|Linux/aarch64/arm64|Linux/arm64/arm64|Darwin/*/universal) ;;
    *) echo "Этот установщик не подходит для $(uname -sm)." >&2; exit 1 ;;
esac

dir="${HOME:?}/.local/bin"
target="$dir/doctor"
if [ -L "$target" ] || { [ -e "$target" ] && [ ! -f "$target" ]; }; then
    echo "Невозможно заменить $target. Проверьте путь установки." >&2
    exit 1
fi

mkdir -p "$dir"
tmp=$(mktemp "$dir/.doctor.XXXXXXXX")
trap 'rm -f "$tmp"' EXIT
install -m 755 "$(dirname "$0")/doctor" "$tmp"
mv -f "$tmp" "$target"
echo "Doctor установлен в $target"
case ":$PATH:" in
    *":$dir:"*) echo "Для запуска введите doctor" ;;
    *) echo "Добавьте $dir в PATH для запуска по имени." ;;
esac
