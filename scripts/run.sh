#!/usr/bin/env bash
set -euo pipefail
export GO111MODULE=on
go mod download
go run ./cmd/bot
