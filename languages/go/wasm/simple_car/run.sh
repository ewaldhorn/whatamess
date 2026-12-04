#!/usr/bin/env bash
set -euo pipefail

# ensure our 'dist' dir exists
mkdir -p dist

# build the Go code, output a wasm binary
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o ./dist/simple_car.wasm ./src/.

# only copy files if build worked, otherwise, it's wasted effort
cp ./html/index.html ./dist/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" ./dist/

# serve it
http-server ./dist/ -p 9000 -c-1 -o
