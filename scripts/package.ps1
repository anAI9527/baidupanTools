param(
  [ValidateSet("all", "windows-amd64")]
  [string]$Target = "windows-amd64"
)

& (Join-Path $PSScriptRoot "build.ps1") -Target $Target -Package
