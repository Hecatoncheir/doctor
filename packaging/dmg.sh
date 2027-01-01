#!/bin/bash
# Общий этап для CLI и Desktop. hdiutil может временно не получить устройство на машине CI.
set -euo pipefail

src=$1
volume=$2
image=$3
for attempt in 1 2 3; do
    if hdiutil create -ov -fs HFS+ -volname "$volume" -srcfolder "$src" -format UDZO "$image"; then
        hdiutil verify "$image"
        exit 0
    fi
    if [[ $attempt == 3 ]]; then exit 1; fi
    sleep 5
done
