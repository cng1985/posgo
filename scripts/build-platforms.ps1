param([string]$Version = "dev", [string[]]$Targets = @("linux/amd64","linux/arm64","windows/amd64"))
$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")
node scripts/release.mjs $Version @Targets
exit $LASTEXITCODE
