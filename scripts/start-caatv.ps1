$ErrorActionPreference = "Stop"

$AppDir = $PSScriptRoot
if (-not $env:CAATV_ADDR) { $env:CAATV_ADDR = ":4545" }
if (-not $env:CAATV_DATA_DIR) { $env:CAATV_DATA_DIR = Join-Path $AppDir ".caatv" }

Write-Host "[caatv] starting packaged app on $($env:CAATV_ADDR)"

if ($env:CAATV_NAME) {
  & (Join-Path $AppDir "caatv.exe") --addr $env:CAATV_ADDR --data-dir $env:CAATV_DATA_DIR --name $env:CAATV_NAME
} else {
  & (Join-Path $AppDir "caatv.exe") --addr $env:CAATV_ADDR --data-dir $env:CAATV_DATA_DIR
}

