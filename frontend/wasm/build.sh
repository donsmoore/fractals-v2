#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
OUTPUT_WASM="$SCRIPT_DIR/fractal.wasm"

rm -f "$OUTPUT_WASM"
GOOS=js GOARCH=wasm go build -o "$OUTPUT_WASM" "$SCRIPT_DIR/fractal.go"

GOROOT=$(go env GOROOT)
cp "$GOROOT/misc/wasm/wasm_exec.js" "$SCRIPT_DIR/wasm_exec.js"

echo "Built WebAssembly module → $OUTPUT_WASM"
