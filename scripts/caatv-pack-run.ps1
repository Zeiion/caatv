# CAATV one-click package + launch (Windows).
#
# Flow:
#   1. Compute a fingerprint (SHA256) of the build inputs: Go sources, the
#      embedded UI assets, and the build config files.
#   2. Compare it with the fingerprint recorded by the previous package run;
#      if it matches and the exe already exists, skip the build.
#   3. When the fingerprint changed (or -Force / the exe is missing), invoke
#      caatv.ps1 build to repackage, then record the new fingerprint.
#   4. Launch the release exe via caatv.ps1 package-start (opens the console
#      page by default).
#
# This file is intentionally ASCII-only: Windows PowerShell 5.1 reads .ps1 files
# in the system ANSI codepage unless they carry a BOM, so non-ASCII text breaks
# parsing on non-UTF-8 locales. Keep it ASCII.
#
# Usage:
#   .\scripts\caatv-pack-run.ps1            # smart package + launch
#   .\scripts\caatv-pack-run.ps1 -Force     # ignore fingerprint, always rebuild
#   .\scripts\caatv-pack-run.ps1 -NoOpen    # do not open the browser
#   .\scripts\caatv-pack-run.ps1 -Foreground

[CmdletBinding()]
param(
  [string]$Addr = $(if ($env:CAATV_ADDR) { $env:CAATV_ADDR } else { ":4545" }),
  [string]$Name = $(if ($env:CAATV_NAME) { $env:CAATV_NAME } else { "" }),
  [string]$DistDir = $(if ($env:CAATV_DIST_DIR) { $env:CAATV_DIST_DIR } else { "" }),
  [switch]$Force,
  [switch]$NoOpen,
  [switch]$Foreground
)

$ErrorActionPreference = "Stop"

$ScriptDir = $PSScriptRoot
$RepoRoot = Split-Path -Parent $ScriptDir
$Caatv = Join-Path $ScriptDir "caatv.ps1"

if (-not (Test-Path -LiteralPath (Join-Path $RepoRoot "go.mod"))) {
  throw "go.mod not found; run this script from the CAATV source repository"
}
if (-not (Test-Path -LiteralPath $Caatv)) {
  throw "caatv.ps1 not found: $Caatv"
}

function Write-Step {
  param([string]$Message)
  Write-Host "[caatv] $Message" -ForegroundColor Cyan
}

$TotalWatch = [System.Diagnostics.Stopwatch]::StartNew()

function Resolve-ReleaseDir {
  if ($DistDir) {
    if ([System.IO.Path]::IsPathRooted($DistDir)) {
      return $DistDir
    }
    return (Join-Path $RepoRoot $DistDir)
  }
  return (Join-Path $RepoRoot "dist\caatv-windows-amd64")
}

# Collect the files that affect the build output: Go sources (excluding tests),
# the embedded UI assets, and the build config files.
function Get-SourceFiles {
  param([string]$Root)
  $files = New-Object System.Collections.Generic.List[string]
  foreach ($dir in @("cmd", "internal", "ui")) {
    $full = Join-Path $Root $dir
    if (Test-Path -LiteralPath $full) {
      Get-ChildItem -LiteralPath $full -Recurse -File -ErrorAction SilentlyContinue |
        Where-Object { $_.Extension -eq ".go" -and $_.Name -notlike "*_test.go" } |
        ForEach-Object { $files.Add($_.FullName) }
    }
  }
  $assetRoot = Join-Path $Root "ui\static"
  if (Test-Path -LiteralPath $assetRoot) {
    Get-ChildItem -LiteralPath $assetRoot -Recurse -File -ErrorAction SilentlyContinue |
      ForEach-Object { $files.Add($_.FullName) }
  }
  foreach ($name in @("go.mod", "go.sum", "tailwind.config.js", "package.json")) {
    $p = Join-Path $Root $name
    if (Test-Path -LiteralPath $p) { $files.Add($p) }
  }
  return $files
}

# Fold every source file's path + content into one stable SHA256 fingerprint.
function Get-SourceHash {
  param([string]$Root)
  $sha = [System.Security.Cryptography.SHA256]::Create()
  try {
    $builder = New-Object System.Text.StringBuilder
    $files = Get-SourceFiles -Root $Root | Sort-Object
    foreach ($file in $files) {
      $relative = $file.Substring($Root.Length).TrimStart('\', '/')
      $bytes = [System.IO.File]::ReadAllBytes($file)
      $digest = [System.BitConverter]::ToString($sha.ComputeHash($bytes)).Replace('-', '')
      [void]$builder.Append($relative).Append('|').Append($digest).Append("`n")
    }
    $final = $sha.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($builder.ToString()))
    return ([System.BitConverter]::ToString($final).Replace('-', '')).ToLower()
  } finally {
    $sha.Dispose()
  }
}

$ReleaseDir = Resolve-ReleaseDir
$ExePath = Join-Path $ReleaseDir "caatv.exe"
$HashPath = Join-Path $ReleaseDir ".source-hash"

Write-Step "Computing source fingerprint..."
$currentHash = Get-SourceHash -Root $RepoRoot
$storedHash = ""
if (Test-Path -LiteralPath $HashPath) {
  $storedHash = (Get-Content -LiteralPath $HashPath -Raw).Trim()
}
$exeExists = Test-Path -LiteralPath $ExePath

if (-not $Force -and $exeExists -and $storedHash -eq $currentHash) {
  Write-Step "Source unchanged (hash $($currentHash.Substring(0, 12))...), skipping build"
} else {
  if ($Force) {
    Write-Step "-Force specified, rebuilding..."
  } elseif (-not $exeExists) {
    Write-Step "Release exe missing, building..."
  } else {
    Write-Step "Source changed, building..."
  }

  Write-Step "Packaging now. The first build also compiles dependencies and"
  Write-Step "may take 1-3 minutes; live 'go build -v' output appears below."
  $buildWatch = [System.Diagnostics.Stopwatch]::StartNew()
  $buildArgs = @("build")
  if ($DistDir) { $buildArgs += @("-DistDir", $DistDir) }
  & $Caatv @buildArgs
  if ($LASTEXITCODE -ne 0) {
    throw "package failed (caatv.ps1 build exit code $LASTEXITCODE)"
  }
  $buildWatch.Stop()
  # Build-Release recreates the release directory, so record the fingerprint
  # only after the build completes.
  if (-not (Test-Path -LiteralPath $ReleaseDir)) {
    New-Item -ItemType Directory -Path $ReleaseDir -Force | Out-Null
  }
  Set-Content -LiteralPath $HashPath -Value $currentHash -NoNewline
  Write-Step ("Package complete in {0:n1}s, fingerprint recorded" -f $buildWatch.Elapsed.TotalSeconds)
}

Write-Step ("Launching CAATV... (elapsed {0:n1}s)" -f $TotalWatch.Elapsed.TotalSeconds)
$startArgs = @("package-start")
if (-not $NoOpen) { $startArgs += "-Open" }
if ($Foreground) { $startArgs += "-Foreground" }
if ($Addr) { $startArgs += @("-Addr", $Addr) }
if ($Name) { $startArgs += @("-Name", $Name) }
if ($DistDir) { $startArgs += @("-DistDir", $DistDir) }
& $Caatv @startArgs
exit $LASTEXITCODE
