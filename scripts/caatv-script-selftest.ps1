[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot

. (Join-Path $PSScriptRoot "caatv.ps1") -Mode help | Out-Null

function Assert-True {
  param([bool]$Condition, [string]$Message)
  if (-not $Condition) {
    throw $Message
  }
}

function Assert-Throws {
  param([scriptblock]$Action, [string]$Message)
  $Thrown = $false
  try {
    & $Action | Out-Null
  } catch {
    $Thrown = $true
  }
  if (-not $Thrown) {
    throw $Message
  }
}

Assert-Throws { Assert-SafeReleaseDir $RepoRoot } "repository root was accepted as a release directory"

$TestRoot = Join-Path $RepoRoot (".caatv-script-selftest-" + [guid]::NewGuid().ToString("N"))
try {
  $EmptyOutput = Join-Path $TestRoot "empty-output"
  $ResolvedEmptyOutput = Assert-SafeReleaseDir $EmptyOutput
  Assert-True ($ResolvedEmptyOutput -eq (Get-NormalizedFullPath $EmptyOutput)) "empty custom output was not resolved"

  $UnmanagedOutput = Join-Path $TestRoot "unmanaged-output"
  New-Item -ItemType Directory -Path $UnmanagedOutput -Force | Out-Null
  Set-Content -LiteralPath (Join-Path $UnmanagedOutput "user-file.txt") -Value "keep"
  Assert-Throws { Assert-SafeReleaseDir $UnmanagedOutput } "unmanaged non-empty output was accepted"

  Set-Content -LiteralPath (Join-Path $UnmanagedOutput ".caatv-release-output") -Value "wrong-owner"
  Assert-Throws { Assert-SafeReleaseDir $UnmanagedOutput } "invalid ownership marker was accepted"

  Set-Content -LiteralPath (Join-Path $UnmanagedOutput ".caatv-release-output") -Value $ReleaseMarkerValue
  Assert-True ([bool](Assert-SafeReleaseDir $UnmanagedOutput)) "managed output was rejected"

  $OriginalAppRoot = $AppRoot
  try {
    $AppRoot = $TestRoot
    $UnmarkedDefaultOutput = Join-Path $AppRoot "dist\caatv-windows-amd64"
    New-Item -ItemType Directory -Path $UnmarkedDefaultOutput -Force | Out-Null
    Set-Content -LiteralPath (Join-Path $UnmarkedDefaultOutput "user-file.txt") -Value "keep"
    Assert-Throws { Assert-SafeReleaseDir $UnmarkedDefaultOutput } "unmarked non-empty default output was accepted"
  } finally {
    $AppRoot = $OriginalAppRoot
  }

  $PidFile = Join-Path $TestRoot "managed.pid"
  $CurrentProcess = Get-Process -Id $PID
  Write-PidFile $PidFile $CurrentProcess
  $PidRecord = Get-PidRecord $PidFile
  Assert-True (Test-PidRecordMatchesProcess $PidRecord $CurrentProcess "server") "fresh PID record did not match"
  $PidRecord.StartTimeUtcTicks++
  Assert-True (-not (Test-PidRecordMatchesProcess $PidRecord $CurrentProcess "server")) "reused PID identity was accepted"

  Set-Content -LiteralPath $PidFile -Value $PID
  $LegacyPidRecord = Get-PidRecord $PidFile
  Assert-True (-not (Test-PidRecordMatchesProcess $LegacyPidRecord $CurrentProcess "server")) "legacy numeric PID record was accepted for force-stop"
} finally {
  Remove-Item -LiteralPath $TestRoot -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Output "caatv PowerShell self-test passed"
