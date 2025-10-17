#!/usr/bin/env bash
set -euo pipefail
export GO111MODULE=on
OUT_DIR="bin"
mkdir -p "$OUT_DIR"
go mod download
go build -o "$OUT_DIR/bot" ./cmd/bot
echo "Built $OUT_DIR/bot"
