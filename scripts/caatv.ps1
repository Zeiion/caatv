[CmdletBinding()]
param(
  [ValidateSet("help", "dev", "build", "package-start", "tauri-dev", "tauri-build", "status", "logs", "stop")]
  [string]$Mode = "help",
  [string]$Addr = $(if ($env:CAATV_ADDR) { $env:CAATV_ADDR } else { ":4545" }),
  [string]$DataDir = $(if ($env:CAATV_DATA_DIR) { $env:CAATV_DATA_DIR } else { ".caatv" }),
  [string]$Name = $(if ($env:CAATV_NAME) { $env:CAATV_NAME } else { "" }),
  [string]$DistDir = $(if ($env:CAATV_DIST_DIR) { $env:CAATV_DIST_DIR } else { "" }),
  [switch]$Lan,
  [switch]$Local,
  [switch]$Open,
  [switch]$NoOpen,
  [switch]$Follow,
  [switch]$NoFollow,
  [switch]$Foreground,
  [switch]$SkipInstall,
  [switch]$Rebuild,
  [int]$TimeoutSeconds = $(if ($env:CAATV_HEALTH_TIMEOUT) { [int]$env:CAATV_HEALTH_TIMEOUT } else { 45 })
)

$ErrorActionPreference = "Stop"

if ($Lan) { $Addr = ":4545" }
if ($Local) { $Addr = "127.0.0.1:4545" }
if ($NoOpen) { $Open = $false }
if ($NoFollow) { $Follow = $false }

$ScriptDir = $PSScriptRoot
$ParentDir = Split-Path -Parent $ScriptDir
if (Test-Path -LiteralPath (Join-Path $ParentDir "go.mod")) {
  $RepoRoot = $ParentDir
  $AppRoot = $RepoRoot
  $HasSource = $true
} elseif (Test-Path -LiteralPath (Join-Path $ScriptDir "go.mod")) {
  $RepoRoot = $ScriptDir
  $AppRoot = $ScriptDir
  $HasSource = $true
} else {
  $RepoRoot = $null
  $AppRoot = $ScriptDir
  $HasSource = $false
}

function Write-CaatvLog {
  param([string]$Message)
  $Now = Get-Date -Format "HH:mm:ss"
  Write-Host "[$Now] [caatv] $Message"
}

function Throw-Caatv {
  param([string]$Message)
  Write-CaatvLog "ERROR: $Message"
  throw $Message
}

function Show-Usage {
  @"
CAATV unified entry

Usage:
  .\scripts\caatv.ps1 dev [options]
  .\scripts\caatv.ps1 build [options]
  .\scripts\caatv.ps1 package-start [options]
  .\scripts\caatv.ps1 tauri-dev [options]
  .\scripts\caatv.ps1 tauri-build [options]
  .\scripts\caatv.ps1 status
  .\scripts\caatv.ps1 logs
  .\scripts\caatv.ps1 stop

Modes:
  dev             Build a local dev binary, serve filesystem UI assets, and run Tailwind watch.
  build           Build the Windows release Go package.
  package-start   Start the release package; builds it first if missing or -Rebuild is used.
  tauri-dev       Start the Tauri desktop shell in development mode.
  tauri-build     Build the Tauri desktop shell package.
  status          Show the managed CAATV process and useful URLs.
  logs            Follow CAATV logs.
  stop            Stop the managed CAATV process and Tailwind watcher.

Options:
  -Addr VALUE           Listen address, default :4545.
  -Local                Shortcut for -Addr 127.0.0.1:4545.
  -Lan                  Shortcut for -Addr :4545.
  -DataDir VALUE        Runtime data directory, default .caatv.
  -Name VALUE           Device display name.
  -DistDir VALUE        Release output directory.
  -Open                 Open the host console after the health check passes.
  -Follow               Follow logs after startup.
  -Foreground           Run the app in the foreground for debugging.
  -SkipInstall          Do not install npm dependencies automatically.
  -Rebuild              Rebuild before package-start.
  -TimeoutSeconds N     Health-check timeout, default 45.
"@
}

function Require-Source {
  if (-not $HasSource) {
    Throw-Caatv "source checkout is required for mode '$Mode'"
  }
}

function Require-Command {
  param([string]$Name)
  if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
    Throw-Caatv "missing command: $Name"
  }
}

function Resolve-FromBase {
  param([string]$Base, [string]$Value)
  if ([System.IO.Path]::IsPathRooted($Value)) {
    return $Value
  }
  return (Join-Path $Base $Value)
}

function Get-NormalizedFullPath {
  param([string]$Path)
  $FullPath = [System.IO.Path]::GetFullPath($Path)
  $Root = [System.IO.Path]::GetPathRoot($FullPath)
  if ($FullPath.Equals($Root, [System.StringComparison]::OrdinalIgnoreCase)) {
    return $Root
  }
  return $FullPath.TrimEnd([char[]]@('\', '/'))
}

function Test-PathContainsProtectedRoot {
  param([string]$Candidate, [string]$ProtectedPath)
  $CandidatePath = Get-NormalizedFullPath $Candidate
  $ProtectedFullPath = Get-NormalizedFullPath $ProtectedPath
  if ($CandidatePath.Equals($ProtectedFullPath, [System.StringComparison]::OrdinalIgnoreCase)) {
    return $true
  }
  $Prefix = $CandidatePath + [System.IO.Path]::DirectorySeparatorChar
  return $ProtectedFullPath.StartsWith($Prefix, [System.StringComparison]::OrdinalIgnoreCase)
}

function Test-PathHasReparseAncestor {
  param([string]$Path)
  $CurrentPath = Get-NormalizedFullPath $Path
  while (-not [string]::IsNullOrWhiteSpace($CurrentPath)) {
    if (Test-Path -LiteralPath $CurrentPath) {
      $Item = Get-Item -LiteralPath $CurrentPath -Force
      if (($Item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        return $true
      }
    }
    $Parent = [System.IO.Directory]::GetParent($CurrentPath)
    if ($null -eq $Parent) {
      break
    }
    $ParentPath = Get-NormalizedFullPath $Parent.FullName
    if ($ParentPath.Equals($CurrentPath, [System.StringComparison]::OrdinalIgnoreCase)) {
      break
    }
    $CurrentPath = $ParentPath
  }
  return $false
}

$RuntimeDir = Resolve-FromBase $AppRoot $DataDir
$LogDir = Join-Path $RuntimeDir "logs"
$PidPath = Join-Path $RuntimeDir "caatv.pid"
$CssPidPath = Join-Path $RuntimeDir "caatv-css.pid"
$OutLog = Join-Path $LogDir "caatv.out.log"
$ErrLog = Join-Path $LogDir "caatv.err.log"
$CssOutLog = Join-Path $LogDir "tailwind.out.log"
$CssErrLog = Join-Path $LogDir "tailwind.err.log"
$ReleaseMarkerValue = "CAATV_RELEASE_OUTPUT_V1"

function Get-BaseUrl {
  param([string]$Value)
  if ($Value -match '^https?://') {
    return $Value.TrimEnd("/")
  }
  if ($Value -match '^:(\d+)$') {
    return "http://127.0.0.1:$($Matches[1])"
  }
  if ($Value -match '^0\.0\.0\.0:(\d+)$') {
    return "http://127.0.0.1:$($Matches[1])"
  }
  if ($Value -match '^\[::\]:(\d+)$') {
    return "http://127.0.0.1:$($Matches[1])"
  }
  if ($Value -match '^([^:]+):(\d+)$') {
    return "http://$($Matches[1]):$($Matches[2])"
  }
  return "http://127.0.0.1:4545"
}

$HostBaseUrl = Get-BaseUrl $Addr
$HostConsoleUrl = "$HostBaseUrl/host"
$HealthUrl = "$HostBaseUrl/api/host"

function Ensure-RuntimeDirs {
  New-Item -ItemType Directory -Path $LogDir -Force | Out-Null
  New-Item -ItemType Directory -Path $RuntimeDir -Force | Out-Null
}

function Get-PidRecord {
  param([string]$Path)
  if (-not (Test-Path -LiteralPath $Path)) {
    return $null
  }
  $Raw = (Get-Content -Raw -LiteralPath $Path).Trim()
  if (-not $Raw) {
    return $null
  }
  $LegacyPid = 0
  if ([int]::TryParse($Raw, [ref]$LegacyPid)) {
    return [PSCustomObject]@{
      Pid = $LegacyPid
      ProcessName = ""
      StartTimeUtcTicks = 0
      Legacy = $true
    }
  }
  try {
    $Record = $Raw | ConvertFrom-Json
  } catch {
    return $null
  }
  $ParsedPid = 0
  if (-not [int]::TryParse([string]$Record.pid, [ref]$ParsedPid)) {
    return $null
  }
  $ParsedTicks = 0L
  if (-not [long]::TryParse([string]$Record.startTimeUtcTicks, [ref]$ParsedTicks)) {
    return $null
  }
  return [PSCustomObject]@{
    Pid = $ParsedPid
    ProcessName = [string]$Record.processName
    StartTimeUtcTicks = $ParsedTicks
    Legacy = $false
  }
}

function Get-PidFromFile {
  param([string]$Path)
  $Record = Get-PidRecord $Path
  if (-not $Record) {
    return $null
  }
  return $Record.Pid
}

function Write-PidFile {
  param([string]$Path, [System.Diagnostics.Process]$Process)
  $Record = [ordered]@{
    pid = $Process.Id
    processName = $Process.ProcessName
    startTimeUtcTicks = $Process.StartTime.ToUniversalTime().Ticks
  }
  $Record | ConvertTo-Json -Compress | Set-Content -LiteralPath $Path -Encoding ASCII
}

function Test-PidRecordMatchesProcess {
  param($Record, [System.Diagnostics.Process]$Process, [string]$Label)
  if (-not $Record -or -not $Process) {
    return $false
  }
  if ($Record.Legacy) {
    # A numeric legacy PID has no start-time identity, so it is never safe to
    # force-stop even when the current process name and path look familiar.
    return $false
  }
  try {
    $CurrentTicks = $Process.StartTime.ToUniversalTime().Ticks
    $CurrentName = $Process.ProcessName
  } catch {
    return $false
  }
  return $CurrentTicks -eq $Record.StartTimeUtcTicks -and
    $CurrentName.Equals($Record.ProcessName, [System.StringComparison]::OrdinalIgnoreCase)
}

function Get-ManagedProcess {
  param([string]$Path)
  $ManagedPid = Get-PidFromFile $Path
  if (-not $ManagedPid) {
    return $null
  }
  return Get-Process -Id $ManagedPid -ErrorAction SilentlyContinue
}

function Stop-PidFile {
  param([string]$Path, [string]$Label)
  $Record = Get-PidRecord $Path
  if (-not $Record) {
    Remove-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
    return
  }
  $ManagedPid = $Record.Pid
  $Process = Get-Process -Id $ManagedPid -ErrorAction SilentlyContinue
  if ($Process) {
    if (-not (Test-PidRecordMatchesProcess $Record $Process $Label)) {
      Write-CaatvLog "refusing to stop $Label pid=$ManagedPid because the PID identity no longer matches"
      Remove-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
      return
    }
    Write-CaatvLog "stopping $Label pid=$ManagedPid"
    Stop-Process -Id $ManagedPid -Force -ErrorAction SilentlyContinue
    for ($Index = 0; $Index -lt 30; $Index++) {
      if (-not (Get-Process -Id $ManagedPid -ErrorAction SilentlyContinue)) {
        break
      }
      Start-Sleep -Milliseconds 100
    }
  }
  Remove-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
}

function Stop-Existing {
  Ensure-RuntimeDirs
  Stop-PidFile $PidPath "server"
  Stop-PidFile $CssPidPath "tailwind"
}

function Show-RecentLogs {
  Write-CaatvLog "recent logs:"
  foreach ($Path in @($ErrLog, $OutLog, $CssErrLog, $CssOutLog)) {
    if (Test-Path -LiteralPath $Path) {
      Write-Host ""
      Write-Host "==> $Path <=="
      Get-Content -LiteralPath $Path -Tail 80 -ErrorAction SilentlyContinue
    }
  }
}

function Follow-LogFiles {
  $Files = @()
  foreach ($Path in @($OutLog, $ErrLog, $CssOutLog, $CssErrLog)) {
    if (Test-Path -LiteralPath $Path) {
      $Files += $Path
    }
  }
  if ($Files.Count -eq 0) {
    Write-CaatvLog "no log files yet: $LogDir"
    return
  }
  Write-CaatvLog "following logs; Ctrl+C stops the log view, use '.\scripts\caatv.ps1 stop' to stop the service"
  Get-Content -LiteralPath $Files -Tail 80 -Wait
}

function Wait-ForHealth {
  $ServerRecord = Get-PidRecord $PidPath
  $ServerPid = if ($ServerRecord) { $ServerRecord.Pid } else { $null }
  for ($Second = 1; $Second -le $TimeoutSeconds; $Second++) {
    $ServerProcess = if ($ServerPid) { Get-Process -Id $ServerPid -ErrorAction SilentlyContinue } else { $null }
    if ($ServerPid -and -not (Test-PidRecordMatchesProcess $ServerRecord $ServerProcess "server")) {
      Write-CaatvLog "server process exited before it became healthy"
      Show-RecentLogs
      throw "server process exited"
    }

    try {
      Invoke-RestMethod -Uri $HealthUrl -TimeoutSec 2 | Out-Null
      Write-CaatvLog "health check passed: $HealthUrl"
      return
    } catch {
      $null = $_
    }

    if ($Second -eq 1 -or ($Second % 3) -eq 0) {
      Write-CaatvLog "waiting for health $Second/${TimeoutSeconds}s: $HealthUrl"
    }
    Start-Sleep -Seconds 1
  }
  Write-CaatvLog "health check timed out after ${TimeoutSeconds}s"
  Show-RecentLogs
  throw "health check timed out"
}

function Join-Args {
  param([string[]]$Values)
  return (($Values | ForEach-Object {
    $Value = [string]$_
    if ($Value -match '[\s"]') {
      '"' + $Value.Replace('"', '\"') + '"'
    } else {
      $Value
    }
  }) -join " ")
}

function Ensure-NodeDeps {
  param([bool]$Required)
  if (-not (Get-Command npm -ErrorAction SilentlyContinue)) {
    if ($Required) {
      Throw-Caatv "npm is required to build CSS"
    }
    Write-CaatvLog "npm not found; using existing CSS and disabling Tailwind watch"
    return $false
  }
  $TailwindModule = Join-Path $RepoRoot "node_modules\tailwindcss"
  if (-not $SkipInstall -and -not (Test-Path -LiteralPath $TailwindModule)) {
    Write-CaatvLog "installing npm dependencies"
    Push-Location $RepoRoot
    try {
      & npm install --no-audit --no-fund
      if ($LASTEXITCODE -ne 0) { throw "npm install failed" }
    } finally {
      Pop-Location
    }
  }
  return $true
}

function Build-CssOnce {
  param([bool]$Required)
  Require-Source
  if (-not (Ensure-NodeDeps $Required)) {
    return
  }
  Write-CaatvLog "building CSS"
  Push-Location $RepoRoot
  try {
    & npm run build:css
    if ($LASTEXITCODE -ne 0) {
      if ($Required) {
        throw "CSS build failed"
      }
      Write-CaatvLog "CSS build failed; continuing with existing ui\static\assets\app.css"
    }
  } finally {
    Pop-Location
  }
}

function Start-TailwindWatch {
  Require-Source
  if (-not (Ensure-NodeDeps $false)) {
    return
  }
  $TailwindBin = Join-Path $RepoRoot "node_modules\.bin\tailwindcss.cmd"
  if (-not (Test-Path -LiteralPath $TailwindBin)) {
    $TailwindBin = Join-Path $RepoRoot "node_modules\.bin\tailwindcss"
  }
  if (-not (Test-Path -LiteralPath $TailwindBin)) {
    Write-CaatvLog "Tailwind binary not found; CSS watch disabled"
    return
  }
  Set-Content -LiteralPath $CssOutLog -Value ""
  Set-Content -LiteralPath $CssErrLog -Value ""
  Write-CaatvLog "starting Tailwind watcher"
  $TailwindArgs = @("-i", ".\ui\static\assets\app.tailwind.css", "-o", ".\ui\static\assets\app.css", "--watch")
  $Process = Start-Process -FilePath $TailwindBin `
    -ArgumentList (Join-Args $TailwindArgs) `
    -WorkingDirectory $RepoRoot `
    -WindowStyle Hidden `
    -RedirectStandardOutput $CssOutLog `
    -RedirectStandardError $CssErrLog `
    -PassThru
  Write-PidFile $CssPidPath $Process
  Write-CaatvLog "Tailwind watcher pid=$($Process.Id)"
}

function Build-DevBinary {
  Require-Source
  Require-Command "go"
  $BinDir = Join-Path $RuntimeDir "bin"
  New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
  $BinPath = Join-Path $BinDir "caatv-dev.exe"
  Write-CaatvLog "building dev server binary: $BinPath"
  Push-Location $RepoRoot
  try {
    & go build -trimpath -o $BinPath .\cmd\caatv-server
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
  } finally {
    Pop-Location
  }
  return $BinPath
}

function Get-ReleaseDistDir {
  if ($DistDir) {
    return (Resolve-FromBase $AppRoot $DistDir)
  }
  return (Join-Path $AppRoot "dist\caatv-windows-amd64")
}

function Assert-SafeReleaseDir {
  param([string]$Path)
  $ReleasePath = Get-NormalizedFullPath $Path
  $Root = [System.IO.Path]::GetPathRoot($ReleasePath)
  if ($ReleasePath.Equals($Root, [System.StringComparison]::OrdinalIgnoreCase)) {
    Throw-Caatv "release directory cannot be a filesystem root: $ReleasePath"
  }
  foreach ($ProtectedPath in @($AppRoot, $RepoRoot, $ScriptDir, $RuntimeDir)) {
    if ($ProtectedPath -and (Test-PathContainsProtectedRoot $ReleasePath $ProtectedPath)) {
      Throw-Caatv "release directory cannot equal or contain a protected CAATV path: $ReleasePath"
    }
  }
  if (Test-PathHasReparseAncestor $ReleasePath) {
    Throw-Caatv "release directory cannot traverse a junction or symbolic link: $ReleasePath"
  }
  $MarkerPath = Join-Path $ReleasePath ".caatv-release-output"
  if (Test-Path -LiteralPath $ReleasePath) {
    $Item = Get-Item -LiteralPath $ReleasePath -Force
    if (-not $Item.PSIsContainer) {
      Throw-Caatv "release directory points to a file: $ReleasePath"
    }
    $HasEntries = @(Get-ChildItem -LiteralPath $ReleasePath -Force -ErrorAction SilentlyContinue).Count -gt 0
    if ($HasEntries) {
      $MarkerValue = if (Test-Path -LiteralPath $MarkerPath) {
        (Get-Content -Raw -LiteralPath $MarkerPath).Trim()
      } else {
        ""
      }
      if (-not $MarkerValue.Equals($ReleaseMarkerValue, [System.StringComparison]::Ordinal)) {
        Throw-Caatv "release directory is not empty and has no valid CAATV ownership marker: $ReleasePath"
      }
    }
  }
  return $ReleasePath
}

function Test-ManagedReleaseDir {
  param([string]$Path)
  $MarkerPath = Join-Path (Get-NormalizedFullPath $Path) ".caatv-release-output"
  if (-not (Test-Path -LiteralPath $MarkerPath)) {
    return $false
  }
  try {
    return (Get-Content -Raw -LiteralPath $MarkerPath).Trim().Equals($ReleaseMarkerValue, [System.StringComparison]::Ordinal)
  } catch {
    return $false
  }
}

function Build-Release {
  Require-Source
  Require-Command "go"
  Build-CssOnce $true
  $ReleaseDir = Assert-SafeReleaseDir (Get-ReleaseDistDir)
  $ExePath = Join-Path $ReleaseDir "caatv.exe"
  $ZipPath = "$ReleaseDir.zip"
  $ExistingOutputIsManaged = Test-ManagedReleaseDir $ReleaseDir
  Write-CaatvLog "building Windows release package: $ReleaseDir"
  if ((Test-Path -LiteralPath $ZipPath) -and -not $ExistingOutputIsManaged) {
    Throw-Caatv "release archive already exists but the output directory has no valid CAATV ownership marker: $ZipPath"
  }
  if (Test-Path -LiteralPath $ReleaseDir) {
    Remove-Item -LiteralPath $ReleaseDir -Recurse -Force
  }
  New-Item -ItemType Directory -Path $ReleaseDir -Force | Out-Null
  Set-Content -LiteralPath (Join-Path $ReleaseDir ".caatv-release-output") -Encoding ASCII -Value $ReleaseMarkerValue

  $OldGoos = $env:GOOS
  $OldGoarch = $env:GOARCH
  $OldCgo = $env:CGO_ENABLED
  try {
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    $env:CGO_ENABLED = "0"
    Push-Location $RepoRoot
    try {
      Write-CaatvLog "compiling server (go build -v; the first run also compiles dependencies)"
      $BuildWatch = [System.Diagnostics.Stopwatch]::StartNew()
      # -v streams each package as it compiles so the build never looks frozen.
      & go build -v -trimpath "-ldflags=-s -w" -o $ExePath .\cmd\caatv-server
      if ($LASTEXITCODE -ne 0) { throw "go build failed" }
      $BuildWatch.Stop()
      Write-CaatvLog ("server compiled in {0:n1}s" -f $BuildWatch.Elapsed.TotalSeconds)
    } finally {
      Pop-Location
    }
  } finally {
    $env:GOOS = $OldGoos
    $env:GOARCH = $OldGoarch
    $env:CGO_ENABLED = $OldCgo
  }

  Copy-Item -LiteralPath (Join-Path $RepoRoot "README.md") -Destination (Join-Path $ReleaseDir "README.md") -Force
  Copy-Item -LiteralPath (Join-Path $RepoRoot "scripts\caatv.ps1") -Destination (Join-Path $ReleaseDir "caatv.ps1") -Force
  if (Test-Path -LiteralPath $ZipPath) {
    Remove-Item -LiteralPath $ZipPath -Force
  }
  $ArchiveFiles = @(
    $ExePath,
    (Join-Path $ReleaseDir "README.md"),
    (Join-Path $ReleaseDir "caatv.ps1")
  )
  Compress-Archive -LiteralPath $ArchiveFiles -DestinationPath $ZipPath -Force
  Write-CaatvLog "release package ready:"
  Write-Host "  $ExePath"
  Write-Host "  $ZipPath"
}

function Get-PackageBinaryPath {
  $LocalExe = Join-Path $ScriptDir "caatv.exe"
  if (Test-Path -LiteralPath $LocalExe) {
    return $LocalExe
  }
  return (Join-Path (Get-ReleaseDistDir) "caatv.exe")
}

function Start-CaatvServer {
  param(
    [string]$BinPath,
    [string]$WorkDir,
    [string[]]$ExtraArgs = @()
  )
  Ensure-RuntimeDirs
  Set-Content -LiteralPath $OutLog -Value ""
  Set-Content -LiteralPath $ErrLog -Value ""

  $AppArgs = @("--addr", $Addr, "--data-dir", $RuntimeDir)
  if ($Name) {
    $AppArgs += @("--name", $Name)
  }
  if ($ExtraArgs.Count -gt 0) {
    $AppArgs += $ExtraArgs
  }

  if ($Foreground) {
    Write-CaatvLog "starting in foreground: $BinPath"
    Write-CaatvLog "host console: $HostConsoleUrl"
    Push-Location $WorkDir
    try {
      & $BinPath @AppArgs
      exit $LASTEXITCODE
    } finally {
      Pop-Location
    }
  }

  Write-CaatvLog "starting server in background"
  Write-CaatvLog "binary: $BinPath"
  Write-CaatvLog "logs: $LogDir"
  $Process = Start-Process -FilePath $BinPath `
    -ArgumentList (Join-Args $AppArgs) `
    -WorkingDirectory $WorkDir `
    -WindowStyle Hidden `
    -RedirectStandardOutput $OutLog `
    -RedirectStandardError $ErrLog `
    -PassThru
  Write-PidFile $PidPath $Process
  Write-CaatvLog "server pid=$($Process.Id)"
  Wait-ForHealth
  Write-CaatvLog "ready"
  Write-Host "  host console: $HostConsoleUrl"
  Write-Host "  remote entry: $HostBaseUrl/"
  Write-Host "  status: .\scripts\caatv.ps1 status"
  Write-Host "  logs: .\scripts\caatv.ps1 logs"
  Write-Host "  stop: .\scripts\caatv.ps1 stop"

  if ($Open) {
    Start-Process $HostConsoleUrl | Out-Null
  }
  if ($Follow) {
    Follow-LogFiles
  }
}

function Invoke-Dev {
  Require-Source
  Ensure-RuntimeDirs
  Stop-Existing
  Build-CssOnce $false
  Start-TailwindWatch
  $BinPath = Build-DevBinary
  Start-CaatvServer -BinPath $BinPath -WorkDir $RepoRoot -ExtraArgs @("--assets-dir", "ui")
}

function Invoke-PackageStart {
  $BinPath = Get-PackageBinaryPath
  if ($Rebuild -or -not (Test-Path -LiteralPath $BinPath)) {
    Write-CaatvLog "release binary missing or rebuild requested"
    Build-Release
    $BinPath = Get-PackageBinaryPath
  }
  if (-not (Test-Path -LiteralPath $BinPath)) {
    Throw-Caatv "release binary not found: $BinPath"
  }
  Stop-Existing
  Start-CaatvServer -BinPath $BinPath -WorkDir (Split-Path -Parent $BinPath)
}

function Invoke-Tauri {
  param([string]$NpmScript)
  Require-Source
  Require-Command "npm"
  $TauriDir = Join-Path $RepoRoot "desktop\tauri-shell"
  if (-not (Test-Path -LiteralPath $TauriDir)) {
    Throw-Caatv "missing Tauri directory: $TauriDir"
  }
  if (-not $SkipInstall -and -not (Test-Path -LiteralPath (Join-Path $TauriDir "node_modules"))) {
    Write-CaatvLog "installing Tauri npm dependencies"
    Push-Location $TauriDir
    try {
      & npm install --no-audit --no-fund
      if ($LASTEXITCODE -ne 0) { throw "npm install failed" }
    } finally {
      Pop-Location
    }
  }
  Write-CaatvLog "running Tauri script: npm run $NpmScript"
  Push-Location $TauriDir
  try {
    & npm run $NpmScript
    exit $LASTEXITCODE
  } finally {
    Pop-Location
  }
}

function Show-Status {
  $ServerRecord = Get-PidRecord $PidPath
  $ServerPid = if ($ServerRecord) { $ServerRecord.Pid } else { $null }
  $ServerProcess = if ($ServerPid) { Get-Process -Id $ServerPid -ErrorAction SilentlyContinue } else { $null }
  if (Test-PidRecordMatchesProcess $ServerRecord $ServerProcess "server") {
    Write-CaatvLog "server running pid=$ServerPid"
  } else {
    Write-CaatvLog "server not running"
  }
  Write-Host "  host console: $HostConsoleUrl"
  Write-Host "  runtime dir: $RuntimeDir"
  Write-Host "  stdout log: $OutLog"
  Write-Host "  stderr log: $ErrLog"
  $TailwindRecord = Get-PidRecord $CssPidPath
  $TailwindPid = if ($TailwindRecord) { $TailwindRecord.Pid } else { $null }
  $TailwindProcess = if ($TailwindPid) { Get-Process -Id $TailwindPid -ErrorAction SilentlyContinue } else { $null }
  if (Test-PidRecordMatchesProcess $TailwindRecord $TailwindProcess "tailwind") {
    Write-Host "  tailwind: running pid=$TailwindPid"
  } else {
    Write-Host "  tailwind: not running"
  }
}

switch ($Mode) {
  "help" {
    Show-Usage
  }
  "dev" {
    Invoke-Dev
  }
  "build" {
    Build-Release
  }
  "package-start" {
    Invoke-PackageStart
  }
  "tauri-dev" {
    Invoke-Tauri "tauri:dev"
  }
  "tauri-build" {
    Invoke-Tauri "tauri:build"
  }
  "status" {
    Show-Status
  }
  "logs" {
    Follow-LogFiles
  }
  "stop" {
    Stop-Existing
    Write-CaatvLog "stopped"
  }
}
