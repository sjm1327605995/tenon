#!/bin/bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o docs/site/tenon.wasm ./example/docs
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" docs/site/wasm_exec.js
gzip -9 -f docs/site/tenon.wasm
hash="$(sha256sum docs/site/tenon.wasm.gz | cut -d' ' -f1)"
printf '{"version":"%s"}\n' "$hash" > docs/site/build.json
printf "Built docs/site/tenon.wasm.gz (%s bytes, %s)\n" "$(wc -c < docs/site/tenon.wasm.gz)" "$hash"
