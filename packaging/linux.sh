#!/bin/bash
set -euo pipefail

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/app"
install -m 755 packaging/install.sh "$stage/app/install.sh"
for arch in amd64 arm64; do
    file="dist/Doctor-$VERSION-linux-$arch.run"
    install -m 755 "dist/doctor-linux-$arch" "$stage/app/doctor"
    makeself --quiet --nox11 --sha256 "$stage/app" "$file" "Doctor $VERSION" ./install.sh "$arch"
    sh "$file" --check
done

export HOME="$stage/home"
sh "dist/Doctor-$VERSION-linux-amd64.run" --quiet
cmp "$HOME/.local/bin/doctor" dist/doctor-linux-amd64
test "$("$HOME/.local/bin/doctor" version)" = "doctor $VERSION"
"$HOME/.local/bin/doctor" list --json
