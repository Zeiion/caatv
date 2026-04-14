$ErrorActionPreference = "Stop"

$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

$DistDir = if ($env:CAATV_DIST_DIR) { $env:CAATV_DIST_DIR } else { "dist\caatv-windows-amd64" }
$ZipPath = "$DistDir.zip"

if (Test-Path $DistDir) { Remove-Item -Recurse -Force $DistDir }
New-Item -ItemType Directory -Path $DistDir | Out-Null

Write-Host "[caatv] building windows package in $DistDir"

$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -trimpath -o (Join-Path $DistDir "caatv.exe") .\cmd\caatv-server

Copy-Item README.md (Join-Path $DistDir "README.md") -Force
Copy-Item .\scripts\start-caatv.bat (Join-Path $DistDir "start-caatv.bat") -Force
Copy-Item .\scripts\start-caatv.ps1 (Join-Path $DistDir "start-caatv.ps1") -Force

if (Test-Path $ZipPath) { Remove-Item -Force $ZipPath }
Compress-Archive -Path (Join-Path $DistDir "*") -DestinationPath $ZipPath -Force

Write-Host "[caatv] package ready:"
Write-Host "  $(Join-Path $DistDir 'caatv.exe')"
Write-Host "  $ZipPath"

