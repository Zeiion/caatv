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

$RuntimeDir = Resolve-FromBase $AppRoot $DataDir
$LogDir = Join-Path $RuntimeDir "logs"
$PidPath = Join-Path $RuntimeDir "caatv.pid"
$CssPidPath = Join-Path $RuntimeDir "caatv-css.pid"
$OutLog = Join-Path $LogDir "caatv.out.log"
$ErrLog = Join-Path $LogDir "caatv.err.log"
$CssOutLog = Join-Path $LogDir "tailwind.out.log"
$CssErrLog = Join-Path $LogDir "tailwind.err.log"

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

function Get-PidFromFile {
  param([string]$Path)
  if (-not (Test-Path -LiteralPath $Path)) {
    return $null
  }
  $Raw = (Get-Content -Raw -LiteralPath $Path).Trim()
  if (-not $Raw) {
    return $null
  }
  $Parsed = 0
  if (-not [int]::TryParse($Raw, [ref]$Parsed)) {
    return $null
  }
  return $Parsed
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
  $ManagedPid = Get-PidFromFile $Path
  if (-not $ManagedPid) {
    Remove-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
    return
  }
  $Process = Get-Process -Id $ManagedPid -ErrorAction SilentlyContinue
  if ($Process) {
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
  $ServerPid = Get-PidFromFile $PidPath
  for ($Second = 1; $Second -le $TimeoutSeconds; $Second++) {
    if ($ServerPid -and -not (Get-Process -Id $ServerPid -ErrorAction SilentlyContinue)) {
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
      & npm ci --no-audit --no-fund
      if ($LASTEXITCODE -ne 0) { throw "npm ci failed" }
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
  $Args = @("-i", ".\ui\static\assets\app.tailwind.css", "-o", ".\ui\static\assets\app.css", "--watch")
  $Process = Start-Process -FilePath $TailwindBin `
    -ArgumentList (Join-Args $Args) `
    -WorkingDirectory $RepoRoot `
    -WindowStyle Hidden `
    -RedirectStandardOutput $CssOutLog `
    -RedirectStandardError $CssErrLog `
    -PassThru
  Set-Content -LiteralPath $CssPidPath -Value $Process.Id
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

function Build-Release {
  Require-Source
  Require-Command "go"
  $ReleaseDir = [IO.Path]::GetFullPath((Get-ReleaseDistDir))
  # A custom output path must never turn a build into deleting source or user data.
  $ReleasePrefix = $ReleaseDir.TrimEnd([IO.Path]::DirectorySeparatorChar) + [IO.Path]::DirectorySeparatorChar
  $SourcePath = [IO.Path]::GetFullPath($RepoRoot)
  if ($SourcePath.Equals($ReleaseDir, [StringComparison]::OrdinalIgnoreCase) -or $SourcePath.StartsWith($ReleasePrefix, [StringComparison]::OrdinalIgnoreCase)) {
    throw "Release directory cannot be the source directory or its parent: $ReleaseDir"
  }
  $InspectPath = $ReleaseDir
  while ($InspectPath) {
    if (Test-Path -LiteralPath $InspectPath) {
      if ((Get-Item -LiteralPath $InspectPath -Force).Attributes -band [IO.FileAttributes]::ReparsePoint) {
        throw "Release directory cannot use a symbolic link or junction: $InspectPath"
      }
    }
    $InspectPath = [IO.Path]::GetDirectoryName($InspectPath)
  }
  if (Test-Path -LiteralPath $ReleaseDir) {
    $ExistingEntries = @(Get-ChildItem -LiteralPath $ReleaseDir -Force)
    $ExpectedEntries = @("caatv.exe", "caatv.ps1", "README.md", "README.en.md", "README.zh-CN.md", "LICENSE", "SECURITY.md", "THIRD_PARTY_NOTICES.md", "CONTRIBUTING.md", "CODE_OF_CONDUCT.md", "CHANGELOG.md", "PRODUCT.md", "DESIGN.md", "caatv_requirements_for_codex.md", "todo-list.md", "TODO.md", "result.md", "docs", "licenses", "mobile", "design-system")
    $UnexpectedEntries = @($ExistingEntries | Where-Object { $_.Name -notin $ExpectedEntries })
    $KnownPackage = (Test-Path -LiteralPath (Join-Path $ReleaseDir "caatv.exe") -PathType Leaf) -and (Test-Path -LiteralPath (Join-Path $ReleaseDir "caatv.ps1") -PathType Leaf)
    if ($ExistingEntries.Count -gt 0 -and (-not $KnownPackage -or $UnexpectedEntries.Count -gt 0)) {
      throw "Refusing to replace a directory with unrelated files or runtime data; choose a new -DistDir: $ReleaseDir"
    }
  }
  Build-CssOnce $true
  $ExePath = Join-Path $ReleaseDir "caatv.exe"
  $ZipPath = "$ReleaseDir.zip"
  Write-CaatvLog "building Windows release package: $ReleaseDir"
  if (Test-Path -LiteralPath $ReleaseDir) {
    Remove-Item -LiteralPath $ReleaseDir -Recurse -Force
  }
  New-Item -ItemType Directory -Path $ReleaseDir -Force | Out-Null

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

  foreach ($Document in @("README.md", "README.zh-CN.md", "LICENSE", "SECURITY.md", "THIRD_PARTY_NOTICES.md", "CONTRIBUTING.md", "CODE_OF_CONDUCT.md", "CHANGELOG.md", "PRODUCT.md", "DESIGN.md", "caatv_requirements_for_codex.md", "todo-list.md", "TODO.md", "result.md")) {
    Copy-Item -LiteralPath (Join-Path $RepoRoot $Document) -Destination $ReleaseDir -Force
  }
  foreach ($Directory in @("docs", "licenses", "design-system")) {
    Copy-Item -LiteralPath (Join-Path $RepoRoot $Directory) -Destination $ReleaseDir -Recurse -Force
  }
  New-Item -ItemType Directory -Path (Join-Path $ReleaseDir "mobile") -Force | Out-Null
  Copy-Item -LiteralPath (Join-Path $RepoRoot "mobile\README.md") -Destination (Join-Path $ReleaseDir "mobile\README.md") -Force
  Copy-Item -LiteralPath (Join-Path $RepoRoot "scripts\caatv.ps1") -Destination (Join-Path $ReleaseDir "caatv.ps1") -Force
  if (Test-Path -LiteralPath $ZipPath) {
    Remove-Item -LiteralPath $ZipPath -Force
  }
  Compress-Archive -Path (Join-Path $ReleaseDir "*") -DestinationPath $ZipPath -Force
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
  Set-Content -LiteralPath $PidPath -Value $Process.Id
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
      & npm ci --no-audit --no-fund
      if ($LASTEXITCODE -ne 0) { throw "npm ci failed" }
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
  $ServerPid = Get-PidFromFile $PidPath
  if ($ServerPid -and (Get-Process -Id $ServerPid -ErrorAction SilentlyContinue)) {
    Write-CaatvLog "server running pid=$ServerPid"
  } else {
    Write-CaatvLog "server not running"
  }
  Write-Host "  host console: $HostConsoleUrl"
  Write-Host "  runtime dir: $RuntimeDir"
  Write-Host "  stdout log: $OutLog"
  Write-Host "  stderr log: $ErrLog"
  $TailwindPid = Get-PidFromFile $CssPidPath
  if ($TailwindPid -and (Get-Process -Id $TailwindPid -ErrorAction SilentlyContinue)) {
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
