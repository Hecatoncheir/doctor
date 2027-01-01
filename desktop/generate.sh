#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
protoc -I api/desktop/v1 --go_out=paths=source_relative:internal/desktop/v1 \
  --go-grpc_out=paths=source_relative:internal/desktop/v1 \
  --dart_out=grpc:desktop/lib/generated api/desktop/v1/desktop.proto
dart desktop/tool/generate_fallback.dart
