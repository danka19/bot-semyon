$ErrorActionPreference = "Stop"
$env:GO111MODULE = "on"

$OutDir = "bin"
if (-not (Test-Path $OutDir)) { New-Item -ItemType Directory -Path $OutDir | Out-Null }

go mod download
go build -o "$OutDir\bot.exe" ./cmd/bot
Write-Host "Built $OutDir\bot.exe"
