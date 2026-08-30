param(
  [string]$ApkPath = ""
)

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
if (-not $ApkPath) {
  $ApkPath = Join-Path $repoRoot "mobile\android\app\build\outputs\apk\debug\app-debug.apk"
}
$resolvedApk = (Resolve-Path -LiteralPath $ApkPath).Path
$downloadDir = Join-Path $repoRoot "ui\static\downloads"
$downloadPath = Join-Path $downloadDir "CAATV-Mobile-0.2.1-debug.apk"
New-Item -ItemType Directory -Path $downloadDir -Force | Out-Null
Copy-Item -LiteralPath $resolvedApk -Destination $downloadPath -Force
$hash = Get-FileHash -Algorithm SHA256 -LiteralPath $downloadPath
$file = Get-Item -LiteralPath $downloadPath
Write-Host "staged $($file.FullName)"
Write-Host "bytes=$($file.Length)"
Write-Host "sha256=$($hash.Hash)"
