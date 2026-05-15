param(
  [switch]$Foreground,
  [switch]$Open,
  [switch]$NoStopExisting
)

$ErrorActionPreference = "Stop"

function Quote-Arg {
  param([string]$Value)
  '"' + $Value.Replace('"', '\"') + '"'
}

function Join-Args {
  param([string[]]$Values)
  ($Values | ForEach-Object { Quote-Arg $_ }) -join " "
}

function Stop-ExistingCaatv {
  param([string]$PidPath)
  if (-not (Test-Path $PidPath)) { return }

  $RawProcessId = (Get-Content -Raw $PidPath).Trim()
  if (-not $RawProcessId) {
    Remove-Item $PidPath -Force
    return
  }

  $ProcessIdValue = [int]$RawProcessId
  $Existing = Get-Process -Id $ProcessIdValue -ErrorAction SilentlyContinue
  if ($Existing) {
    Write-Host "[caatv] stopping existing packaged process pid=$ProcessIdValue"
    Stop-Process -Id $ProcessIdValue -Force -ErrorAction SilentlyContinue
    for ($Index = 0; $Index -lt 20; $Index++) {
      if (-not (Get-Process -Id $ProcessIdValue -ErrorAction SilentlyContinue)) { break }
      Start-Sleep -Milliseconds 100
    }
  }
  Remove-Item $PidPath -Force -ErrorAction SilentlyContinue
}

function Get-HostUrl {
  param([string]$Addr)
  if ([string]::IsNullOrWhiteSpace($Addr)) { return "http://127.0.0.1:4545/host" }
  if ($Addr.StartsWith(":")) { return "http://127.0.0.1$Addr/host" }
  if ($Addr.StartsWith("0.0.0.0:")) { return "http://127.0.0.1:$($Addr.Substring(8))/host" }
  if ($Addr.StartsWith("[::]:")) { return "http://127.0.0.1:$($Addr.Substring(5))/host" }
  if ($Addr -match "^[a-zA-Z][a-zA-Z0-9+.-]*://") { return "$Addr/host" }
  "http://$Addr/host"
}

$AppDir = $PSScriptRoot
$AppExe = Join-Path $AppDir "caatv.exe"
if (-not (Test-Path $AppExe)) {
  throw "missing executable: $AppExe"
}

if (-not $env:CAATV_ADDR) { $env:CAATV_ADDR = ":4545" }
if (-not $env:CAATV_DATA_DIR) { $env:CAATV_DATA_DIR = Join-Path $AppDir ".caatv" }

$RuntimeDir = if ([System.IO.Path]::IsPathRooted($env:CAATV_DATA_DIR)) {
  $env:CAATV_DATA_DIR
} else {
  Join-Path $AppDir $env:CAATV_DATA_DIR
}
$LogDir = Join-Path $RuntimeDir "logs"
$PidPath = Join-Path $RuntimeDir "caatv.pid"

New-Item -ItemType Directory -Path $LogDir -Force | Out-Null

$AppArgs = @("--addr", $env:CAATV_ADDR, "--data-dir", $env:CAATV_DATA_DIR)
if ($env:CAATV_NAME) {
  $AppArgs += @("--name", $env:CAATV_NAME)
}

if ($Foreground) {
  Write-Host "[caatv] starting packaged app in foreground on $($env:CAATV_ADDR)"
  & $AppExe @AppArgs
  exit $LASTEXITCODE
}

if (-not $NoStopExisting) {
  Stop-ExistingCaatv $PidPath
}

$OutLog = Join-Path $LogDir "caatv.out.log"
$ErrLog = Join-Path $LogDir "caatv.err.log"
$Process = Start-Process `
  -FilePath $AppExe `
  -ArgumentList (Join-Args $AppArgs) `
  -WorkingDirectory $AppDir `
  -RedirectStandardOutput $OutLog `
  -RedirectStandardError $ErrLog `
  -PassThru

Set-Content -Path $PidPath -Value $Process.Id
Start-Sleep -Milliseconds 900
$Process.Refresh()

if ($Process.HasExited) {
  Write-Host "[caatv] packaged process exited immediately with code $($Process.ExitCode)"
  if (Test-Path $ErrLog) {
    Get-Content $ErrLog -Tail 30
  }
  exit $Process.ExitCode
}

$HostUrl = Get-HostUrl $env:CAATV_ADDR
Write-Host "[caatv] started packaged app pid=$($Process.Id)"
Write-Host "[caatv] host console: $HostUrl"
Write-Host "[caatv] stdout log: $OutLog"
Write-Host "[caatv] stderr log: $ErrLog"

if ($Open) {
  Start-Process $HostUrl | Out-Null
}
