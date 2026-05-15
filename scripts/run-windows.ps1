param(
  [switch]$Foreground,
  [switch]$NoBuild,
  [switch]$NoOpen,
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
    Write-Host "[caatv] stopping existing process pid=$ProcessIdValue"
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

$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

if (-not $env:CAATV_ADDR) { $env:CAATV_ADDR = ":4545" }
if (-not $env:CAATV_DATA_DIR) { $env:CAATV_DATA_DIR = ".caatv" }

$RuntimeDir = Join-Path $RootDir ".caatv"
$BinDir = Join-Path $RuntimeDir "bin"
$LogDir = Join-Path $RuntimeDir "logs"
$PidPath = Join-Path $RuntimeDir "caatv.pid"
$ExePath = Join-Path $BinDir "caatv-local.exe"

New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
New-Item -ItemType Directory -Path $LogDir -Force | Out-Null

if (-not $NoBuild) {
  Write-Host "[caatv] building local executable"
  go build -trimpath -o $ExePath .\cmd\caatv-server
} elseif (-not (Test-Path $ExePath)) {
  throw "missing local executable: $ExePath"
}

$AppArgs = @("--addr", $env:CAATV_ADDR, "--data-dir", $env:CAATV_DATA_DIR)
if ($env:CAATV_NAME) {
  $AppArgs += @("--name", $env:CAATV_NAME)
}

if ($Foreground) {
  Write-Host "[caatv] starting in foreground on $($env:CAATV_ADDR)"
  & $ExePath @AppArgs
  exit $LASTEXITCODE
}

if (-not $NoStopExisting) {
  Stop-ExistingCaatv $PidPath
}

$OutLog = Join-Path $LogDir "caatv.out.log"
$ErrLog = Join-Path $LogDir "caatv.err.log"
$Process = Start-Process `
  -FilePath $ExePath `
  -ArgumentList (Join-Args $AppArgs) `
  -WorkingDirectory $RootDir `
  -RedirectStandardOutput $OutLog `
  -RedirectStandardError $ErrLog `
  -PassThru

Set-Content -Path $PidPath -Value $Process.Id
Start-Sleep -Milliseconds 900
$Process.Refresh()

if ($Process.HasExited) {
  Write-Host "[caatv] process exited immediately with code $($Process.ExitCode)"
  if (Test-Path $ErrLog) {
    Get-Content $ErrLog -Tail 30
  }
  exit $Process.ExitCode
}

$HostUrl = Get-HostUrl $env:CAATV_ADDR
Write-Host "[caatv] started pid=$($Process.Id)"
Write-Host "[caatv] host console: $HostUrl"
Write-Host "[caatv] stdout log: $OutLog"
Write-Host "[caatv] stderr log: $ErrLog"

if (-not $NoOpen) {
  Start-Process $HostUrl | Out-Null
}
