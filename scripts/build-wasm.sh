#!/usr/bin/env bash
# Builds the rules engine for the browser into web/static and enforces the
# size budget (< 2 MB gzipped).
set -euo pipefail
cd "$(dirname "$0")/.."
out=web/static
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/engine.wasm" ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
budget=$((2 * 1024 * 1024))
size=$(gzip -9 -c "$out/engine.wasm" | wc -c | tr -d ' ')
echo "engine.wasm: $(wc -c < "$out/engine.wasm" | tr -d ' ') bytes, ${size} gzipped (budget ${budget})"
if [ "$size" -ge "$budget" ]; then
  echo "WASM size budget exceeded" >&2
  exit 1
fi
