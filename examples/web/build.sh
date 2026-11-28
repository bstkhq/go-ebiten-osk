#!/bin/sh
set -eu

# Run from the repository root. Both files come from the selected Go toolchain.
output=${1:-target/web/go-ebiten-osk}
mkdir -p "$output"
GOOS=js GOARCH=wasm go build -tags ebitenosk_nohook -o "$output/demo.wasm" ./examples/demo/main.go
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$output/"
cp examples/web/index.html "$output/"
