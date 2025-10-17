$ErrorActionPreference = "Stop"
$env:GO111MODULE = "on"
go mod download
go run ./cmd/bot
