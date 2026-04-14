$ErrorActionPreference = "Stop"

$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

if (-not $env:CAATV_ADDR) { $env:CAATV_ADDR = ":4545" }
if (-not $env:CAATV_DATA_DIR) { $env:CAATV_DATA_DIR = ".caatv" }

Write-Host "[caatv] starting on $($env:CAATV_ADDR)"

if ($env:CAATV_NAME) {
  go run .\cmd\caatv-server --addr $env:CAATV_ADDR --data-dir $env:CAATV_DATA_DIR --name $env:CAATV_NAME
} else {
  go run .\cmd\caatv-server --addr $env:CAATV_ADDR --data-dir $env:CAATV_DATA_DIR
}

