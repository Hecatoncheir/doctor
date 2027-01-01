#!/bin/bash
set -eu
test "$(id -u)" != 0
export HOME="/tmp/Профиль Doctor"
export XDG_CONFIG_HOME="$HOME" DOCTOR_CHECKS="$HOME/Мои проверки"
mkdir -p "$HOME/doctor"
cp /dist/doctor-minimal-linux-amd64 "$HOME/Мой Doctor"
chmod +x "$HOME/Мой Doctor"
cp /dist/official.wasm "$HOME/doctor/official.bundle"
sha256sum "$HOME/doctor/official.bundle"
cd "$HOME"
printf '%s\n' '{"startup":"all","language":"ru"}' >doctor/config.json
for loc in C C.UTF-8; do
  export LC_ALL=$loc
  for check in system.memory storage.space; do
    ./Мой\ Doctor check "$check" --json > report
    grep -Eq '"status":"(WARN|PASS)"' report
    grep -q '"errors":\[\]' report
    echo "$loc $check OK"
  done
done
printf 'y\n' | ./Мой\ Doctor optimize startup
grep -q '"startup":"quick"' doctor/config.json
printf 'y\n' | ./Мой\ Doctor rollback settings
grep -q '"startup":"all"' doctor/config.json
