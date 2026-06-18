$ErrorActionPreference = "Stop"
$env:Path = "C:\Program Files\Go\bin;$env:Path"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location -LiteralPath $root

Write-Host "=== Running tests ==="
go test ./...
if ($LASTEXITCODE -ne 0) {
    Write-Host "Tests FAILED. Build aborted." -ForegroundColor Red
    exit 1
}

Write-Host "=== Building ==="
go build -o ispss-token.exe .
Write-Host "Build successful: ispss-token.exe" -ForegroundColor Green
