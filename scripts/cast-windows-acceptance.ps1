# CAATV Windows cast acceptance test.
#
# This script is intentionally ASCII-only. Windows PowerShell 5.1 may read
# UTF-8 files without a BOM through the active ANSI code page.
#
# Exit codes:
#   0 = all automated checks passed and all manual checks were confirmed
#   1 = at least one automated or manual check failed
#   2 = no failure, but one or more checks are warned, skipped, or need confirmation

[CmdletBinding()]
param(
  [string]$BaseUrl = "http://127.0.0.1:4545",
  [string]$Token = "",
  [string]$MediaUrl = "https://interactive-examples.mdn.mozilla.net/media/cc0-videos/flower.mp4",
  [string]$PageUrl = "",
  [string]$StartDisplay = "",
  [string]$HandoffDisplay = "",
  [ValidateSet("auto", "chrome", "msedge", "brave", "chromium")]
  [string]$ExpectedBrowser = "auto",
  [ValidateRange(8, 120)]
  [int]$WaitSeconds = 25,
  [switch]$SkipMedia,
  [switch]$SkipPage,
  [switch]$NonInteractive,
  [switch]$RequireTauriHidden,
  [switch]$RequireNegativeCoordinates,
  [string]$ReportPath = ""
)

Set-StrictMode -Version 2.0
$ErrorActionPreference = "Stop"

$BaseUrl = $BaseUrl.TrimEnd("/")
if ([string]::IsNullOrWhiteSpace($PageUrl)) {
  $PageUrl = "$BaseUrl/desktop?caatvCastAcceptance=1"
}
if ([string]::IsNullOrWhiteSpace($ReportPath)) {
  $stamp = Get-Date -Format "yyyyMMdd-HHmmss"
  $ReportPath = Join-Path ([IO.Path]::GetTempPath()) "caatv-cast-acceptance-$stamp.json"
}

$script:Results = @()
$script:FatalError = $null
$script:Bootstrap = $null
$script:Displays = @()
$script:InstalledBrowsers = @()
$script:SelectedStartDisplay = $null
$script:SelectedHandoffDisplay = $null
$script:CastMayBeActive = $false
$script:PreTauriWindow = $null
$script:PreTauriQuerySucceeded = $false
$script:CimWarningShown = $false
$script:NegativeDisplays = @()
$script:NegativeCoverageEvidence = @()
$script:NegativeCoverageFinalized = $false
$script:AcceptanceScriptPath = [string]$PSCommandPath
$script:ProvenanceStart = $null
$script:ProvenanceEnd = $null
$script:ProvenanceFinalized = $false

function Write-Step {
  param([string]$Message)
  Write-Host "[caatv-cast] $Message" -ForegroundColor Cyan
}

function Write-Detail {
  param([string]$Message)
  Write-Host "  $Message" -ForegroundColor DarkGray
}

function Get-ObjectValue {
  param(
    [object]$Object,
    [string]$Name,
    [object]$Default = $null
  )
  if ($null -eq $Object) {
    return $Default
  }
  $property = $Object.PSObject.Properties[$Name]
  if ($null -eq $property) {
    return $Default
  }
  return $property.Value
}

function Test-ActiveCastIdentity {
  param(
    [object]$Status,
    [string]$CastId
  )
  if ($null -eq $Status -or [string]::IsNullOrWhiteSpace($CastId)) {
    return $false
  }
  return (
    [bool](Get-ObjectValue $Status "active" $false) -and
    [string](Get-ObjectValue $Status "id" "") -eq $CastId
  )
}

function Add-Result {
  param(
    [string]$Id,
    [ValidateSet("PASS", "FAIL", "WARN", "MANUAL", "SKIP")]
    [string]$Status,
    [string]$Message,
    [object]$Details = $null
  )
  $entry = [pscustomobject][ordered]@{
    id = $Id
    status = $Status
    message = $Message
    details = $Details
    at = (Get-Date).ToString("o")
  }
  $script:Results += $entry
  $color = switch ($Status) {
    "PASS" { "Green" }
    "FAIL" { "Red" }
    "WARN" { "Yellow" }
    "MANUAL" { "Yellow" }
    default { "DarkGray" }
  }
  Write-Host ("[{0}] {1}" -f $Status, $Message) -ForegroundColor $color
}

function Format-RequestError {
  param([object]$ErrorRecord)
  $message = [string](Get-ObjectValue $ErrorRecord.Exception "Message" "request failed")
  try {
    $response = Get-ObjectValue $ErrorRecord.Exception "Response"
    if ($null -ne $response) {
      $stream = $response.GetResponseStream()
      if ($null -ne $stream) {
        $reader = New-Object IO.StreamReader($stream)
        try {
          $body = $reader.ReadToEnd().Trim()
          if (-not [string]::IsNullOrWhiteSpace($body)) {
            return "$message; body=$body"
          }
        } finally {
          $reader.Dispose()
        }
      }
    }
  } catch {
    # Preserve the original request error when the response body is unavailable.
  }
  return $message
}

function Invoke-CaatvJson {
  param(
    [ValidateSet("GET", "POST")]
    [string]$Method,
    [string]$Path,
    [object]$Body = $null,
    [int]$TimeoutSec = 12
  )
  $headers = @{ Accept = "application/json" }
  if (-not [string]::IsNullOrWhiteSpace($Token)) {
    $headers["X-CAATV-Token"] = $Token
  }
  $parameters = @{
    Uri = "$BaseUrl$Path"
    Method = $Method
    Headers = $headers
    TimeoutSec = $TimeoutSec
  }
  if ($null -ne $Body) {
    $parameters["ContentType"] = "application/json; charset=utf-8"
    $parameters["Body"] = ($Body | ConvertTo-Json -Depth 8 -Compress)
  }
  try {
    return Invoke-RestMethod @parameters
  } catch {
    throw (Format-RequestError $_)
  }
}

function Get-DisplayLabel {
  param([object]$Display)
  if ($null -eq $Display) {
    return "<none>"
  }
  $index = [int](Get-ObjectValue $Display "index" 0)
  $alias = [string](Get-ObjectValue $Display "alias" "")
  $name = [string](Get-ObjectValue $Display "name" "")
  $label = if ($index -gt 0) { "E$index" } else { [string](Get-ObjectValue $Display "id" "display") }
  if (-not [string]::IsNullOrWhiteSpace($alias)) {
    $label += " $alias"
  } elseif (-not [string]::IsNullOrWhiteSpace($name)) {
    $label += " $name"
  }
  $x = [int](Get-ObjectValue $Display "x" 0)
  $y = [int](Get-ObjectValue $Display "y" 0)
  $width = [int](Get-ObjectValue $Display "width" 0)
  $height = [int](Get-ObjectValue $Display "height" 0)
  return "$label [$x,$y ${width}x$height]"
}

function Resolve-Display {
  param(
    [string]$Selector,
    [object[]]$Displays
  )
  if ([string]::IsNullOrWhiteSpace($Selector)) {
    return $null
  }
  $needle = $Selector.Trim().ToLowerInvariant()
  foreach ($display in $Displays) {
    $id = [string](Get-ObjectValue $display "id" "")
    $index = [int](Get-ObjectValue $display "index" 0)
    $deviceName = [string](Get-ObjectValue $display "deviceName" "")
    $name = [string](Get-ObjectValue $display "name" "")
    $alias = [string](Get-ObjectValue $display "alias" "")
    $candidates = @($id, [string]$index, "e$index", "display-$index", $deviceName, $name, $alias)
    foreach ($candidate in $candidates) {
      if (-not [string]::IsNullOrWhiteSpace($candidate) -and $candidate.Trim().ToLowerInvariant() -eq $needle) {
        return $display
      }
    }
  }
  return $null
}

function Select-Displays {
  param([object[]]$Displays)
  if ($Displays.Count -eq 0) {
    throw "CAATV returned no displays"
  }

  $start = Resolve-Display $StartDisplay $Displays
  if (-not [string]::IsNullOrWhiteSpace($StartDisplay) -and $null -eq $start) {
    throw "StartDisplay '$StartDisplay' was not found"
  }
  if ($null -eq $start) {
    $start = @($Displays | Where-Object { [bool](Get-ObjectValue $_ "primary" $false) } | Select-Object -First 1)[0]
  }
  if ($null -eq $start) {
    $start = $Displays[0]
  }

  $handoff = Resolve-Display $HandoffDisplay $Displays
  if (-not [string]::IsNullOrWhiteSpace($HandoffDisplay) -and $null -eq $handoff) {
    throw "HandoffDisplay '$HandoffDisplay' was not found"
  }
  if ($null -eq $handoff -and $Displays.Count -gt 1) {
    $startID = [string](Get-ObjectValue $start "id" "")
    $handoff = @(
      $Displays |
        Where-Object { [string](Get-ObjectValue $_ "id" "") -ne $startID } |
        Sort-Object @{ Expression = {
          $x = [int](Get-ObjectValue $_ "x" 0)
          $y = [int](Get-ObjectValue $_ "y" 0)
          if ($x -lt 0 -or $y -lt 0) { 0 } else { 1 }
        } }, @{ Expression = { [int](Get-ObjectValue $_ "index" 0) } } |
        Select-Object -First 1
    )[0]
  }

  if ($null -ne $handoff -and -not [string]::IsNullOrWhiteSpace($HandoffDisplay)) {
    $startID = [string](Get-ObjectValue $start "id" "")
    $handoffID = [string](Get-ObjectValue $handoff "id" "")
    if ($startID -eq $handoffID) {
      throw "StartDisplay and HandoffDisplay must identify different connected displays"
    }
  }

  $script:SelectedStartDisplay = $start
  $script:SelectedHandoffDisplay = $handoff
}

function Find-InstalledChromiumBrowsers {
  $roots = @()
  $programFiles = [Environment]::GetEnvironmentVariable("ProgramFiles")
  $programFilesX86 = [Environment]::GetEnvironmentVariable("ProgramFiles(x86)")
  $localAppData = [Environment]::GetEnvironmentVariable("LOCALAPPDATA")
  if (-not [string]::IsNullOrWhiteSpace($programFiles)) {
    $roots += $programFiles
  }
  if (-not [string]::IsNullOrWhiteSpace($programFilesX86)) {
    $roots += $programFilesX86
  }
  if (-not [string]::IsNullOrWhiteSpace($localAppData)) {
    $roots += $localAppData
  }
  $candidates = @(
    @{ name = "chrome"; relative = "Google\Chrome\Application\chrome.exe" },
    @{ name = "msedge"; relative = "Microsoft\Edge\Application\msedge.exe" },
    @{ name = "brave"; relative = "BraveSoftware\Brave-Browser\Application\brave.exe" },
    @{ name = "chromium"; relative = "Chromium\Application\chrome.exe" }
  )
  $found = @()
  foreach ($candidate in $candidates) {
    foreach ($root in $roots) {
      $path = Join-Path $root $candidate.relative
      if (Test-Path -LiteralPath $path -PathType Leaf) {
        $found += [pscustomobject]@{ name = $candidate.name; path = $path }
        break
      }
    }
  }
  return @($found)
}

function Initialize-WindowInspector {
  if ("CAATVAcceptance.NativeWindows" -as [type]) {
    return
  }
  Add-Type -TypeDefinition @"
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;

namespace CAATVAcceptance {
  public sealed class WindowSnapshot {
    public long Handle { get; set; }
    public int ProcessId { get; set; }
    public string Title { get; set; }
    public bool Visible { get; set; }
    public bool Minimized { get; set; }
    public bool Maximized { get; set; }
	public int Dpi { get; set; }
    public int Left { get; set; }
    public int Top { get; set; }
    public int Right { get; set; }
    public int Bottom { get; set; }
  }

  public static class NativeWindows {
    private delegate bool EnumWindowsProc(IntPtr hWnd, IntPtr lParam);

    [StructLayout(LayoutKind.Sequential)]
    private struct RECT {
      public int Left;
      public int Top;
      public int Right;
      public int Bottom;
    }

    [DllImport("user32.dll")]
    private static extern bool EnumWindows(EnumWindowsProc callback, IntPtr lParam);
    [DllImport("user32.dll")]
    private static extern uint GetWindowThreadProcessId(IntPtr hWnd, out uint processId);
    [DllImport("user32.dll")]
    private static extern bool GetWindowRect(IntPtr hWnd, out RECT rect);
    [DllImport("user32.dll")]
    private static extern bool IsWindowVisible(IntPtr hWnd);
    [DllImport("user32.dll")]
    private static extern bool IsIconic(IntPtr hWnd);
    [DllImport("user32.dll")]
    private static extern bool IsZoomed(IntPtr hWnd);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    private static extern int GetWindowText(IntPtr hWnd, StringBuilder text, int maxCount);
	[DllImport("user32.dll")]
	private static extern IntPtr SetThreadDpiAwarenessContext(IntPtr value);
	[DllImport("user32.dll")]
	private static extern uint GetDpiForWindow(IntPtr hWnd);

	public static bool EnablePerMonitorV2() {
	  try { return SetThreadDpiAwarenessContext(new IntPtr(-4)) != IntPtr.Zero; } catch (EntryPointNotFoundException) { return false; }
	}

	private static int ReadDpi(IntPtr hWnd) {
	  try { return (int)GetDpiForWindow(hWnd); } catch (EntryPointNotFoundException) { return 0; }
	}

    public static WindowSnapshot[] ForProcess(int wantedProcessId) {
      var result = new List<WindowSnapshot>();
      EnumWindows(delegate(IntPtr hWnd, IntPtr lParam) {
        uint processId;
        GetWindowThreadProcessId(hWnd, out processId);
        if (processId != (uint)wantedProcessId) {
          return true;
        }
        RECT rect;
        if (!GetWindowRect(hWnd, out rect)) {
          return true;
        }
        var title = new StringBuilder(1024);
        GetWindowText(hWnd, title, title.Capacity);
        result.Add(new WindowSnapshot {
          Handle = hWnd.ToInt64(),
          ProcessId = wantedProcessId,
          Title = title.ToString(),
          Visible = IsWindowVisible(hWnd),
          Minimized = IsIconic(hWnd),
          Maximized = IsZoomed(hWnd),
		  Dpi = ReadDpi(hWnd),
          Left = rect.Left,
          Top = rect.Top,
          Right = rect.Right,
          Bottom = rect.Bottom
        });
        return true;
      }, IntPtr.Zero);
      return result.ToArray();
    }
  }
}
"@
	$script:DpiInspectorReady = [CAATVAcceptance.NativeWindows]::EnablePerMonitorV2()
	if ($script:DpiInspectorReady) {
	  Add-Result "window.dpi-awareness" "PASS" "Window inspection uses per-monitor V2 physical coordinates"
	} else {
	  Add-Result "window.dpi-awareness" "WARN" "Per-monitor V2 DPI context could not be enabled; mixed-scale window coordinates require manual confirmation"
	}
}

function Get-CimProcessesByProfile {
  param([string]$ProfileLeaf)
  $profilePath = Join-Path ([IO.Path]::GetTempPath()) $ProfileLeaf
  try {
    $processes = @(
      Get-CimInstance Win32_Process -ErrorAction Stop |
        Where-Object {
          $_.Name -match "^(chrome|msedge|brave|chromium)\.exe$" -and
          -not [string]::IsNullOrWhiteSpace($_.CommandLine) -and
          $_.CommandLine.IndexOf($profilePath, [StringComparison]::OrdinalIgnoreCase) -ge 0
        }
    )
    return [pscustomobject][ordered]@{
      querySucceeded = $true
      processes = $processes
      error = $null
    }
  } catch {
    $queryError = [string]$_.Exception.Message
    if (-not $script:CimWarningShown) {
      Add-Result "process.cim" "WARN" "Win32_Process query failed; process and window checks are incomplete" $queryError
      $script:CimWarningShown = $true
    }
    return [pscustomobject][ordered]@{
      querySucceeded = $false
      processes = @()
      error = $queryError
    }
  }
}

function Get-CimProcessesByName {
  param([string]$NamePattern)
  try {
    $processes = @(
      Get-CimInstance Win32_Process -ErrorAction Stop |
        Where-Object { $_.Name -match $NamePattern }
    )
    return [pscustomobject][ordered]@{
      querySucceeded = $true
      processes = $processes
      error = $null
    }
  } catch {
    $queryError = [string]$_.Exception.Message
    if (-not $script:CimWarningShown) {
      Add-Result "process.cim" "WARN" "Win32_Process query failed; process and window checks are incomplete" $queryError
      $script:CimWarningShown = $true
    }
    return [pscustomobject][ordered]@{
      querySucceeded = $false
      processes = @()
      error = $queryError
    }
  }
}

function Get-ProcessWindows {
  param(
    [object[]]$Processes,
    [string]$Kind
  )
  $windows = @()
  foreach ($process in $Processes) {
    $pidValue = [int](Get-ObjectValue $process "ProcessId" 0)
    if ($pidValue -le 0) {
      continue
    }
    $name = Get-BrowserNameForProcess $process
    foreach ($window in [CAATVAcceptance.NativeWindows]::ForProcess($pidValue)) {
      $width = [Math]::Max(0, $window.Right - $window.Left)
      $height = [Math]::Max(0, $window.Bottom - $window.Top)
      if ($width -le 1 -or $height -le 1) {
        continue
      }
      $windows += [pscustomobject][ordered]@{
        kind = $Kind
        processId = $pidValue
        browser = $name
        handle = $window.Handle
        title = $window.Title
        visible = $window.Visible
        minimized = $window.Minimized
        maximized = $window.Maximized
		dpi = $window.Dpi
        left = $window.Left
        top = $window.Top
        right = $window.Right
        bottom = $window.Bottom
        width = $width
        height = $height
      }
    }
  }
  return @($windows)
}

function Get-BrowserNameForProcess {
  param([object]$Process)
  $name = ([string](Get-ObjectValue $Process "Name" "unknown.exe")).ToLowerInvariant().Replace(".exe", "")
  $path = ([string](Get-ObjectValue $Process "ExecutablePath" "")).ToLowerInvariant()
  $commandLine = ([string](Get-ObjectValue $Process "CommandLine" "")).ToLowerInvariant()
  $identity = "$path $commandLine"
  foreach ($browser in $script:InstalledBrowsers) {
    $candidatePath = ([string](Get-ObjectValue $browser "path" "")).ToLowerInvariant()
    if (-not [string]::IsNullOrWhiteSpace($candidatePath) -and $identity.IndexOf($candidatePath, [StringComparison]::OrdinalIgnoreCase) -ge 0) {
      return [string](Get-ObjectValue $browser "name" $name)
    }
  }
  if ($identity -like "*\microsoft\edge\*") {
    return "msedge"
  }
  if ($identity -like "*\bravesoftware\brave-browser\*") {
    return "brave"
  }
  if ($identity -like "*\chromium\*") {
    return "chromium"
  }
  if ($identity -like "*\google\chrome\*") {
    return "chrome"
  }
  if ([string]::IsNullOrWhiteSpace($path)) {
    $matchingCandidates = @($script:InstalledBrowsers | Where-Object {
      $candidateLeaf = [IO.Path]::GetFileName([string](Get-ObjectValue $_ "path" ""))
      -not [string]::IsNullOrWhiteSpace($candidateLeaf) -and $candidateLeaf.ToLowerInvariant().Replace(".exe", "") -eq $name
    })
    if ($matchingCandidates.Count -eq 1) {
      return [string](Get-ObjectValue $matchingCandidates[0] "name" $name)
    }
  }
  return $name
}

function Get-CastWindows {
  param(
    [ValidateSet("media", "page")]
    [string]$Mode,
    [string]$ReceiverKind = ""
  )
  $kind = "receiver"
  if ($Mode -eq "page") {
    $kind = "page"
    $query = Get-CimProcessesByProfile "caatv-cast-page"
  } elseif ($ReceiverKind -eq "tauri") {
    $kind = "tauri"
    $query = Get-CimProcessesByName "^caatv-desktop-shell\.exe$"
  } else {
    $query = Get-CimProcessesByProfile "caatv-cast-receiver"
  }
  $processes = @((Get-ObjectValue $query "processes" @()))
  $windows = @()
  if ([bool](Get-ObjectValue $query "querySucceeded" $false)) {
    $windows = @(Get-ProcessWindows $processes $kind)
  }
  return [pscustomobject][ordered]@{
    querySucceeded = [bool](Get-ObjectValue $query "querySucceeded" $false)
    processes = $processes
    windows = $windows
    error = Get-ObjectValue $query "error"
  }
}

function Get-LargestWindow {
  param([object[]]$Windows)
  return @(
    $Windows |
      Sort-Object @{ Expression = { if ([bool](Get-ObjectValue $_ "visible" $false)) { 0 } else { 1 } } },
                  @{ Expression = { -([int](Get-ObjectValue $_ "width" 0) * [int](Get-ObjectValue $_ "height" 0)) } } |
      Select-Object -First 1
  )[0]
}

function Test-WindowOnDisplay {
  param(
    [object]$Window,
    [object]$Display
  )
  if ($null -eq $Window -or $null -eq $Display) {
    return [pscustomobject]@{ pass = $false; centerInside = $false; coverage = 0.0 }
  }
  $displayLeft = [int](Get-ObjectValue $Display "x" 0)
  $displayTop = [int](Get-ObjectValue $Display "y" 0)
  $displayRight = $displayLeft + [int](Get-ObjectValue $Display "width" 0)
  $displayBottom = $displayTop + [int](Get-ObjectValue $Display "height" 0)
  $windowLeft = [int](Get-ObjectValue $Window "left" 0)
  $windowTop = [int](Get-ObjectValue $Window "top" 0)
  $windowRight = [int](Get-ObjectValue $Window "right" 0)
  $windowBottom = [int](Get-ObjectValue $Window "bottom" 0)
  $centerX = $windowLeft + [int](($windowRight - $windowLeft) / 2)
  $centerY = $windowTop + [int](($windowBottom - $windowTop) / 2)
  $centerInside = $centerX -ge $displayLeft -and $centerX -lt $displayRight -and $centerY -ge $displayTop -and $centerY -lt $displayBottom
  $intersectionWidth = [Math]::Max(0, [Math]::Min($windowRight, $displayRight) - [Math]::Max($windowLeft, $displayLeft))
  $intersectionHeight = [Math]::Max(0, [Math]::Min($windowBottom, $displayBottom) - [Math]::Max($windowTop, $displayTop))
  $windowArea = [Math]::Max(1.0, [double](($windowRight - $windowLeft) * ($windowBottom - $windowTop)))
	$displayArea = [Math]::Max(1.0, [double](($displayRight - $displayLeft) * ($displayBottom - $displayTop)))
  $coverage = ([double]$intersectionWidth * [double]$intersectionHeight) / $windowArea
	$displayCoverage = ([double]$intersectionWidth * [double]$intersectionHeight) / $displayArea
  return [pscustomobject][ordered]@{
	pass = [bool](Get-ObjectValue $Window "visible" $false) -and -not [bool](Get-ObjectValue $Window "minimized" $false) -and $centerInside -and $coverage -ge 0.80 -and $displayCoverage -ge 0.90
    centerInside = $centerInside
    coverage = [Math]::Round($coverage, 4)
	displayCoverage = [Math]::Round($displayCoverage, 4)
    window = $Window
    display = [pscustomobject]@{
      id = Get-ObjectValue $Display "id" ""
      x = $displayLeft
      y = $displayTop
      width = $displayRight - $displayLeft
      height = $displayBottom - $displayTop
    }
  }
}

function Get-VisibleLargeCastWindows {
  param(
    [object[]]$Windows,
    [object[]]$Displays
  )
  $candidates = @()
  foreach ($window in $Windows) {
    $visible = [bool](Get-ObjectValue $window "visible" $false)
    $minimized = [bool](Get-ObjectValue $window "minimized" $false)
    $width = [int](Get-ObjectValue $window "width" 0)
    $height = [int](Get-ObjectValue $window "height" 0)
    if (-not $visible -or $minimized -or $width -lt 480 -or $height -lt 270) {
      continue
    }
    $candidateDisplay = $null
    $candidateAssessment = $null
    foreach ($display in $Displays) {
      $assessment = Test-WindowOnDisplay $window $display
      if ([bool](Get-ObjectValue $assessment "centerInside" $false)) {
        $candidateDisplay = $display
        $candidateAssessment = $assessment
        break
      }
    }
    $candidates += [pscustomobject][ordered]@{
      handle = Get-ObjectValue $window "handle" 0
      processId = Get-ObjectValue $window "processId" 0
      displayId = Get-ObjectValue $candidateDisplay "id" ""
      assessment = $candidateAssessment
      window = $window
    }
  }
  return @($candidates)
}

function Test-CastStatusTerminalFailure {
  param([object]$Status)
  if ($null -eq $Status) {
    return $false
  }
  $state = ([string](Get-ObjectValue $Status "status" "")).ToLowerInvariant()
  $presentation = ([string](Get-ObjectValue $Status "presentationStatus" "")).ToLowerInvariant()
  $errorMessage = [string](Get-ObjectValue $Status "error" "")
  $presentationError = [string](Get-ObjectValue $Status "presentationError" "")
  return (
    [bool](Get-ObjectValue $Status "cleanupPending" $false) -or
    $state -eq "error" -or
    $presentation -eq "error" -or
    -not [string]::IsNullOrWhiteSpace($errorMessage) -or
    -not [string]::IsNullOrWhiteSpace($presentationError)
  )
}

function Test-CastPresentationReady {
  param(
    [object]$Status,
    [string]$CastId,
    [ValidateSet("media", "page")]
    [string]$Mode,
    [object]$Display = $null,
    [string]$ExpectedReceiverKind = "",
    [int]$MinimumPresentationSeq = 0,
    [int]$MaximumPresentationSeq = [int]::MaxValue
  )
  if (-not (Test-ActiveCastIdentity $Status $CastId) -or (Test-CastStatusTerminalFailure $Status)) {
    return $false
  }
  if (([string](Get-ObjectValue $Status "mode" "")).ToLowerInvariant() -ne $Mode.ToLowerInvariant()) {
    return $false
  }
  if (([string](Get-ObjectValue $Status "presentationStatus" "")).ToLowerInvariant() -ne "presented") {
    return $false
  }
  $presentationSeq = [int](Get-ObjectValue $Status "presentationSeq" 0)
  if ($presentationSeq -lt $MinimumPresentationSeq -or $presentationSeq -gt $MaximumPresentationSeq) {
    return $false
  }
  $actualKind = ([string](Get-ObjectValue $Status "receiverKind" "")).ToLowerInvariant()
  if ($actualKind -ne $ExpectedReceiverKind.Trim().ToLowerInvariant()) {
    return $false
  }
  if ($null -ne $Display -and -not [bool](Get-ObjectValue (Test-StatusDisplay $Status $Display) "pass" $false)) {
    return $false
  }
  return $true
}

function Wait-CastReady {
  param(
    [string]$CastId,
    [ValidateSet("media", "page")]
    [string]$Mode
  )
  $deadline = (Get-Date).AddSeconds($WaitSeconds)
  $last = $null
  do {
    $last = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
    $id = [string](Get-ObjectValue $last "id" "")
    $status = ([string](Get-ObjectValue $last "status" "")).ToLowerInvariant()
    if ([bool](Get-ObjectValue $last "active" $false) -and $id -eq $CastId) {
      if (Test-CastStatusTerminalFailure $last) {
        return [pscustomobject][ordered]@{ castId = $CastId; matched = $true; status = $last }
      }
      $presented = ([string](Get-ObjectValue $last "presentationStatus" "")).ToLowerInvariant() -eq "presented"
      if ($Mode -eq "page" -and $presented -and $status -eq "loaded") {
        return [pscustomobject][ordered]@{ castId = $CastId; matched = $true; status = $last }
      }
      if ($Mode -eq "media" -and $presented -and $status -eq "playing") {
        return [pscustomobject][ordered]@{ castId = $CastId; matched = $true; status = $last }
      }
    }
    Start-Sleep -Milliseconds 500
  } while ((Get-Date) -lt $deadline)
  $matched = Test-ActiveCastIdentity $last $CastId
  return [pscustomobject][ordered]@{ castId = $CastId; matched = $matched; status = $last }
}

function Wait-WindowOnDisplay {
  param(
    [ValidateSet("media", "page")]
    [string]$Mode,
    [string]$ReceiverKind,
    [object]$Display,
    [string]$CastId,
    [switch]$RequirePresented,
    [int]$MinimumPresentationSeq = 0,
    [int]$MaximumPresentationSeq = [int]::MaxValue
  )
  $deadline = (Get-Date).AddSeconds($WaitSeconds)
  $lastWindows = @()
  $lastCandidates = @()
  $lastQuery = $null
  $statusBefore = $null
  $statusAfter = $null
  $best = $null
  # Page casts use a Chromium window but do not own the media receiver lease.
  $expectedStatusReceiverKind = if ($Mode -eq "page") { "" } else { $ReceiverKind }
  do {
    $statusBefore = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
    if (-not (Test-ActiveCastIdentity $statusBefore $CastId)) {
      return [pscustomobject]@{
        pass = $false
        sessionMatched = $false
        querySucceeded = $false
        assessment = $best
        windows = $lastWindows
        candidateWindows = $lastCandidates
        queryError = $null
        statusBefore = $statusBefore
        statusAfter = $statusBefore
      }
    }
    if (Test-CastStatusTerminalFailure $statusBefore) {
      return [pscustomobject]@{
        pass = $false
        sessionMatched = $true
        querySucceeded = [bool](Get-ObjectValue $lastQuery "querySucceeded" $false)
        assessment = $best
        windows = $lastWindows
        candidateWindows = $lastCandidates
        queryError = Get-ObjectValue $lastQuery "error"
        statusBefore = $statusBefore
        statusAfter = $statusBefore
      }
    }
    $presentationReady = -not $RequirePresented -or (Test-CastPresentationReady $statusBefore $CastId $Mode $Display $expectedStatusReceiverKind $MinimumPresentationSeq $MaximumPresentationSeq)
    $lastQuery = Get-CastWindows $Mode $ReceiverKind
    $lastWindows = @((Get-ObjectValue $lastQuery "windows" @()))
    $lastCandidates = @()
    if ([bool](Get-ObjectValue $lastQuery "querySucceeded" $false)) {
      foreach ($window in $lastWindows) {
        $assessment = Test-WindowOnDisplay $window $Display
        if ($null -eq $best -or [double](Get-ObjectValue $assessment "coverage" 0) -gt [double](Get-ObjectValue $best "coverage" 0)) {
          $best = $assessment
        }
      }
      $lastCandidates = @(Get-VisibleLargeCastWindows $lastWindows $script:Displays)
      $targetCandidates = @($lastCandidates | Where-Object {
        [string](Get-ObjectValue $_ "displayId" "") -eq [string](Get-ObjectValue $Display "id" "") -and
        [bool](Get-ObjectValue (Get-ObjectValue $_ "assessment") "pass" $false)
      })
      $uniqueTargetWindow = $lastCandidates.Count -eq 1 -and $targetCandidates.Count -eq 1
      if ($presentationReady -and $uniqueTargetWindow) {
        $assessment = Get-ObjectValue $targetCandidates[0] "assessment"
        $statusAfter = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
        $sessionMatched = Test-ActiveCastIdentity $statusAfter $CastId
        if (-not $sessionMatched -or (Test-CastStatusTerminalFailure $statusAfter)) {
          return [pscustomobject]@{
            pass = $false
            sessionMatched = $sessionMatched
            querySucceeded = $true
            assessment = $assessment
            windows = $lastWindows
            candidateWindows = $lastCandidates
            queryError = $null
            statusBefore = $statusBefore
            statusAfter = $statusAfter
          }
        }
        $afterReady = -not $RequirePresented -or (Test-CastPresentationReady $statusAfter $CastId $Mode $Display $expectedStatusReceiverKind $MinimumPresentationSeq $MaximumPresentationSeq)
        if ($afterReady) {
          return [pscustomobject]@{
            pass = $true
            sessionMatched = $sessionMatched
            querySucceeded = $true
            assessment = $assessment
            windows = $lastWindows
            candidateWindows = $lastCandidates
            queryError = $null
            statusBefore = $statusBefore
            statusAfter = $statusAfter
          }
        }
      }
    }
    Start-Sleep -Milliseconds 400
  } while ((Get-Date) -lt $deadline)
  $statusAfter = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
  return [pscustomobject]@{
    pass = $false
    sessionMatched = Test-ActiveCastIdentity $statusAfter $CastId
    querySucceeded = [bool](Get-ObjectValue $lastQuery "querySucceeded" $false)
    assessment = $best
    windows = $lastWindows
    candidateWindows = $lastCandidates
    queryError = Get-ObjectValue $lastQuery "error"
    statusBefore = $statusBefore
    statusAfter = $statusAfter
  }
}

function Wait-CastInactive {
  param([string]$CastId = "")
  $deadline = (Get-Date).AddSeconds([Math]::Min($WaitSeconds, 15))
  $last = $null
  $identityRequired = -not [string]::IsNullOrWhiteSpace($CastId)
  do {
    $last = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
    $actualID = [string](Get-ObjectValue $last "id" "")
    if (-not [bool](Get-ObjectValue $last "active" $false)) {
      return [pscustomobject][ordered]@{
        castId = $CastId
        matched = -not $identityRequired -or $actualID -eq $CastId
        status = $last
      }
    }
    if ($identityRequired -and $actualID -ne $CastId) {
      return [pscustomobject][ordered]@{ castId = $CastId; matched = $false; status = $last }
    }
    Start-Sleep -Milliseconds 350
  } while ((Get-Date) -lt $deadline)
  return [pscustomobject][ordered]@{
    castId = $CastId
    matched = -not $identityRequired -or [string](Get-ObjectValue $last "id" "") -eq $CastId
    status = $last
  }
}

function Wait-ProfileProcessesGone {
  param([string]$ProfileLeaf)
  $deadline = (Get-Date).AddSeconds(8)
  $lastQuery = $null
  do {
    $lastQuery = Get-CimProcessesByProfile $ProfileLeaf
    $remaining = @((Get-ObjectValue $lastQuery "processes" @()))
    if ([bool](Get-ObjectValue $lastQuery "querySucceeded" $false) -and $remaining.Count -eq 0) {
      return $lastQuery
    }
    Start-Sleep -Milliseconds 400
  } while ((Get-Date) -lt $deadline)
  return $lastQuery
}

function Test-StatusDisplay {
  param(
    [object]$Status,
    [object]$Display
  )
  $actualID = [string](Get-ObjectValue $Status "receiverDisplayId" "")
  $expectedID = [string](Get-ObjectValue $Display "id" "")
  $actualX = [int](Get-ObjectValue $Status "receiverDisplayX" 0)
  $actualY = [int](Get-ObjectValue $Status "receiverDisplayY" 0)
  $actualWidth = [int](Get-ObjectValue $Status "receiverDisplayWidth" 0)
  $actualHeight = [int](Get-ObjectValue $Status "receiverDisplayHeight" 0)
  $expectedX = [int](Get-ObjectValue $Display "x" 0)
  $expectedY = [int](Get-ObjectValue $Display "y" 0)
  $expectedWidth = [int](Get-ObjectValue $Display "width" 0)
  $expectedHeight = [int](Get-ObjectValue $Display "height" 0)
  return [pscustomobject][ordered]@{
    pass = $actualID -eq $expectedID -and $actualX -eq $expectedX -and $actualY -eq $expectedY -and $actualWidth -eq $expectedWidth -and $actualHeight -eq $expectedHeight
    actual = [pscustomobject]@{ id = $actualID; x = $actualX; y = $actualY; width = $actualWidth; height = $actualHeight }
    expected = [pscustomobject]@{ id = $expectedID; x = $expectedX; y = $expectedY; width = $expectedWidth; height = $expectedHeight }
  }
}

function Register-NegativeCoordinateCoverage {
  param(
    [ValidateSet("media", "page")]
    [string]$Mode,
    [ValidateSet("start", "handoff")]
    [string]$Phase,
    [string]$CastId,
    [object]$Display,
    [object]$Status,
    [object]$WindowResult
  )
  if ($null -eq $Display -or -not (Test-ActiveCastIdentity $Status $CastId)) {
    return
  }
  $displayIsNegative = (
    [int](Get-ObjectValue $Display "x" 0) -lt 0 -or
    [int](Get-ObjectValue $Display "y" 0) -lt 0
  )
  if (-not $displayIsNegative) {
    return
  }
  $statusDisplay = Test-StatusDisplay $Status $Display
  if (-not [bool](Get-ObjectValue $statusDisplay "pass" $false) -or -not [bool](Get-ObjectValue $WindowResult "pass" $false)) {
    return
  }
  $script:NegativeCoverageEvidence += [pscustomobject][ordered]@{
    mode = $Mode
    phase = $Phase
    castId = $CastId
    display = $Display
    status = $Status
    window = Get-ObjectValue $WindowResult "assessment"
  }
}

function Complete-NegativeCoordinateAssessment {
  if ($script:NegativeCoverageFinalized) {
    return
  }
  $script:NegativeCoverageFinalized = $true
  if ($script:NegativeCoverageEvidence.Count -gt 0) {
    Add-Result "display.negative" "PASS" "A same-session cast status and real window both covered a negative-coordinate display" $script:NegativeCoverageEvidence
    return
  }
  if ($RequireNegativeCoordinates) {
    Add-Result "display.negative" "FAIL" "No same-session start or handoff produced both exact status bounds and a real window on a negative-coordinate display" @{ connectedNegativeDisplays = $script:NegativeDisplays; selectedStartDisplay = $script:SelectedStartDisplay; selectedHandoffDisplay = $script:SelectedHandoffDisplay }
    return
  }
  if ($script:NegativeDisplays.Count -gt 0) {
    Add-Result "display.negative" "WARN" "Negative-coordinate display coverage was not proven by both same-session status and window evidence" $script:NegativeDisplays
  } else {
    Add-Result "display.negative" "SKIP" "No negative-coordinate display is connected; reconnect or rearrange a secondary display to cover this case"
  }
}

function Assert-BrowserExpectation {
  param(
    [string]$Id,
    [object]$WindowResult,
    [string]$Context
  )
  $assessment = Get-ObjectValue $WindowResult "assessment"
  $window = Get-ObjectValue $assessment "window"
  $actual = [string](Get-ObjectValue $window "browser" "")
  if ([string]::IsNullOrWhiteSpace($actual)) {
    Add-Result $Id "WARN" "$Context browser process could not be identified" $WindowResult
    return
  }
  if ($ExpectedBrowser -eq "auto") {
    Add-Result $Id "PASS" "$Context used $actual" @{ actual = $actual; expected = "auto" }
  } elseif ($actual -eq $ExpectedBrowser) {
    Add-Result $Id "PASS" "$Context used expected browser $actual" @{ actual = $actual; expected = $ExpectedBrowser }
  } else {
    Add-Result $Id "FAIL" "$Context used $actual, expected $ExpectedBrowser" @{ actual = $actual; expected = $ExpectedBrowser }
  }
}

function Confirm-ManualCheck {
  param(
    [string]$Id,
    [string]$Question
  )
  if ($NonInteractive) {
    Add-Result $Id "MANUAL" "$Question (not answered in -NonInteractive mode)"
    return
  }
  while ($true) {
    try {
      $answer = (Read-Host "$Question [Y]es / [N]o / [S]kip").Trim().ToLowerInvariant()
    } catch {
      Add-Result $Id "MANUAL" "$Question (console input unavailable)"
      return
    }
    switch ($answer) {
      "y" { Add-Result $Id "PASS" $Question; return }
      "yes" { Add-Result $Id "PASS" $Question; return }
      "n" { Add-Result $Id "FAIL" $Question; return }
      "no" { Add-Result $Id "FAIL" $Question; return }
      "s" { Add-Result $Id "MANUAL" "$Question (skipped)"; return }
      "skip" { Add-Result $Id "MANUAL" "$Question (skipped)"; return }
      default { Write-Host "Please enter Y, N, or S." -ForegroundColor Yellow }
    }
  }
}

function Stop-CastSafely {
  param(
    [string]$ExpectedCastId = "",
    [string]$ResultPrefix = "cleanup"
  )
  $identityRequired = -not [string]::IsNullOrWhiteSpace($ExpectedCastId)
  $preStatus = $null
  $preflightSucceeded = $false
  $expectedMatched = -not $identityRequired
  try {
    $preStatus = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
    $preflightSucceeded = $true
    $preActive = [bool](Get-ObjectValue $preStatus "active" $false)
    $preID = [string](Get-ObjectValue $preStatus "id" "")
    if ($identityRequired) {
      $expectedMatched = $preActive -and $preID -eq $ExpectedCastId
      if (-not $expectedMatched) {
        if (-not $preActive -and $preID -eq $ExpectedCastId) {
          Add-Result "$ResultPrefix.stop.session" "FAIL" "Expected cast $ExpectedCastId was already inactive before the stop request, so this run cannot prove it executed stop" @{ expectedCastId = $ExpectedCastId; actualCastId = $preID; status = $preStatus }
        } else {
          Add-Result "$ResultPrefix.stop.session" "FAIL" "Expected cast $ExpectedCastId is no longer the active cast before stop" @{ expectedCastId = $ExpectedCastId; actualCastId = $preID; status = $preStatus }
        }
      }
    }
    if (-not $preActive) {
      return [pscustomobject][ordered]@{
        requestSucceeded = $true
        preflightSucceeded = $true
        expectedMatched = $expectedMatched
        cleanupAttempted = $false
        preStatus = $preStatus
        stopStatus = $preStatus
      }
    }
  } catch {
    Add-Result "$ResultPrefix.stop.preflight" "FAIL" "Cast status could not be verified before stop" ([string]$_.Exception.Message)
  }

  try {
    $stopCastID = if ($identityRequired) { $ExpectedCastId } else { [string](Get-ObjectValue $preStatus "id" "") }
    if ([string]::IsNullOrWhiteSpace($stopCastID)) {
      throw "The active cast ID could not be established before stop"
    }
    $stopStatus = Invoke-CaatvJson "POST" "/api/cast/stop" @{ id = $stopCastID } 10
    $script:CastMayBeActive = $false
    return [pscustomobject][ordered]@{
      requestSucceeded = $true
      preflightSucceeded = $preflightSucceeded
      expectedMatched = $expectedMatched
      cleanupAttempted = $true
      preStatus = $preStatus
      stopStatus = $stopStatus
    }
  } catch {
    Add-Result "$ResultPrefix.stop.request" "FAIL" "CAATV cast stop request failed" ([string]$_.Exception.Message)
    return [pscustomobject][ordered]@{
      requestSucceeded = $false
      preflightSucceeded = $preflightSucceeded
      expectedMatched = $expectedMatched
      cleanupAttempted = $true
      preStatus = $preStatus
      stopStatus = $null
    }
  }
}

function Get-TauriWindowSnapshot {
  $query = Get-CastWindows "media" "tauri"
  $windows = @((Get-ObjectValue $query "windows" @()))
  return [pscustomobject][ordered]@{
    querySucceeded = [bool](Get-ObjectValue $query "querySucceeded" $false)
    window = Get-LargestWindow $windows
    error = Get-ObjectValue $query "error"
  }
}

function Test-MediaStopRestoration {
  param(
    [string]$ReceiverKind,
    [object[]]$Displays
  )
  $receiverQuery = Wait-ProfileProcessesGone "caatv-cast-receiver"
  $receiverQuerySucceeded = [bool](Get-ObjectValue $receiverQuery "querySucceeded" $false)
  $receiverProcesses = @((Get-ObjectValue $receiverQuery "processes" @()))
  if (-not $receiverQuerySucceeded) {
    Add-Result "media.stop.process" "FAIL" "The dedicated receiver profile could not be verified after stop because Win32_Process query failed" @{ error = Get-ObjectValue $receiverQuery "error" }
  } elseif ($receiverProcesses.Count -gt 0) {
    Add-Result "media.stop.process" "FAIL" "The dedicated receiver profile still has $($receiverProcesses.Count) process(es) after stop" @{ processIds = @($receiverProcesses | ForEach-Object { $_.ProcessId }) }
  } else {
    Add-Result "media.stop.process" "PASS" "No standalone receiver profile process remains after stop"
  }

  Start-Sleep -Seconds 2
  if ($ReceiverKind -eq "tauri") {
    $afterQuery = Get-TauriWindowSnapshot
    if (-not [bool](Get-ObjectValue $afterQuery "querySucceeded" $false)) {
      Add-Result "media.stop.window" "FAIL" "Tauri window restoration could not be verified because Win32_Process query failed" @{ error = Get-ObjectValue $afterQuery "error" }
      return
    }
    $after = Get-ObjectValue $afterQuery "window"
    if ($null -eq $script:PreTauriWindow) {
      if ($null -eq $after -or -not [bool](Get-ObjectValue $after "visible" $false)) {
        Add-Result "media.stop.window" "PASS" "Tauri cast presentation is no longer visible after stop" $after
      } else {
        $isFullDisplay = $false
        foreach ($display in $Displays) {
          $assessment = Test-WindowOnDisplay $after $display
          if ([bool](Get-ObjectValue $assessment "pass" $false)) {
            $isFullDisplay = $true
            break
          }
        }
        if ($isFullDisplay) {
          Add-Result "media.stop.window" "FAIL" "Tauri remains as a visible full-display cast window after stop" $after
        } else {
          Add-Result "media.stop.window" "WARN" "Tauri is visible after stop; no pre-cast window state was available for exact comparison" $after
        }
      }
      return
    }
    if ($null -eq $after) {
      Add-Result "media.stop.window" "FAIL" "Tauri window disappeared, so its pre-cast state could not be restored" @{ before = $script:PreTauriWindow }
      return
    }
    $sameVisibility = [bool](Get-ObjectValue $after "visible" $false) -eq [bool](Get-ObjectValue $script:PreTauriWindow "visible" $false)
    $sameMinimized = [bool](Get-ObjectValue $after "minimized" $false) -eq [bool](Get-ObjectValue $script:PreTauriWindow "minimized" $false)
    $leftDelta = [Math]::Abs([int](Get-ObjectValue $after "left" 0) - [int](Get-ObjectValue $script:PreTauriWindow "left" 0))
    $topDelta = [Math]::Abs([int](Get-ObjectValue $after "top" 0) - [int](Get-ObjectValue $script:PreTauriWindow "top" 0))
    $widthDelta = [Math]::Abs([int](Get-ObjectValue $after "width" 0) - [int](Get-ObjectValue $script:PreTauriWindow "width" 0))
    $heightDelta = [Math]::Abs([int](Get-ObjectValue $after "height" 0) - [int](Get-ObjectValue $script:PreTauriWindow "height" 0))
    $sameBounds = $leftDelta -le 12 -and $topDelta -le 12 -and $widthDelta -le 24 -and $heightDelta -le 24
    if ($sameVisibility -and $sameMinimized -and $sameBounds) {
      Add-Result "media.stop.window" "PASS" "Tauri restored its pre-cast visibility, minimized state, and bounds" @{ before = $script:PreTauriWindow; after = $after }
    } else {
      Add-Result "media.stop.window" "FAIL" "Tauri did not restore its pre-cast window state" @{ before = $script:PreTauriWindow; after = $after }
    }
    return
  }

  if (-not $receiverQuerySucceeded) {
    Add-Result "media.stop.window" "FAIL" "Standalone receiver window cleanup could not be verified because Win32_Process query failed" @{ error = Get-ObjectValue $receiverQuery "error" }
    return
  }
  $receiverWindows = @(Get-ProcessWindows $receiverProcesses "receiver")
  $visible = @($receiverWindows | Where-Object { [bool](Get-ObjectValue $_ "visible" $false) -and -not [bool](Get-ObjectValue $_ "minimized" $false) })
  if ($visible.Count -eq 0) {
    Add-Result "media.stop.window" "PASS" "No visible standalone receiver window remains after stop" @{ profileProcesses = $receiverProcesses.Count }
  } else {
    Add-Result "media.stop.window" "FAIL" "A visible standalone receiver window remains after stop" @{ windows = $visible; profileProcesses = $receiverProcesses.Count }
  }
}

function Get-PresentedMediaStatus {
  param([string]$CastId)
  $status = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
  if (-not (Test-ActiveCastIdentity $status $CastId)) {
    throw "Media cast $CastId is no longer the active session"
  }
  if (Test-CastStatusTerminalFailure $status) {
    throw "Media cast $CastId entered an error or cleanup-pending state"
  }
  if (([string](Get-ObjectValue $status "mode" "")).ToLowerInvariant() -ne "media") {
    throw "Cast $CastId is no longer a media session"
  }
  if (([string](Get-ObjectValue $status "presentationStatus" "")).ToLowerInvariant() -ne "presented") {
    throw "Media cast $CastId is no longer presented"
  }
  return $status
}

function Invoke-ExactCastControl {
  param(
    [string]$CastId,
    [string]$Action,
    [object]$Value = $null
  )
  $body = @{ id = $CastId; action = $Action }
  if ($null -ne $Value) {
    $body["value"] = [double]$Value
  }
  $response = Invoke-CaatvJson "POST" "/api/cast/control" $body 12
  if (-not (Test-ActiveCastIdentity $response $CastId)) {
    throw "Cast control $Action returned another or inactive session"
  }
  if (Test-CastStatusTerminalFailure $response) {
    throw "Cast control $Action returned an error or cleanup-pending state"
  }
  return $response
}

function Restore-MediaPlaybackBestEffort {
  param([string]$CastId)
  try {
    Invoke-ExactCastControl $CastId "resume" | Out-Null
  } catch {
    # The exact cast may already have stopped or changed; never resume another session.
  }
}

function Get-ReceiverHeartbeatEvidence {
  param([object]$Status)
  $raw = [string](Get-ObjectValue $Status "receiverUpdatedAt" "")
  if ([string]::IsNullOrWhiteSpace($raw)) {
    throw "Receiver heartbeat timestamp is missing"
  }
  $timestamp = [DateTimeOffset]::MinValue
  if (-not [DateTimeOffset]::TryParse(
    $raw,
    [Globalization.CultureInfo]::InvariantCulture,
    [Globalization.DateTimeStyles]::AllowWhiteSpaces,
    [ref]$timestamp
  )) {
    throw "Receiver heartbeat timestamp '$raw' is invalid"
  }
  $utc = $timestamp.ToUniversalTime()
  if ($utc.UtcDateTime.Year -le 1) {
    throw "Receiver heartbeat timestamp has not been initialized"
  }
  return [pscustomobject][ordered]@{
    raw = $raw
    utc = $utc.ToString("o")
    utcTicks = $utc.Ticks
  }
}

function Wait-FreshMediaHeartbeat {
  param(
    [string]$CastId,
    [object]$AfterHeartbeat,
    [string]$ExpectedState,
    [scriptblock]$Predicate = $null,
    [string]$PredicateDescription = "",
    [int]$TimeoutSeconds = 8
  )
  $baselineTicks = [long](Get-ObjectValue $AfterHeartbeat "utcTicks" 0)
  if ($baselineTicks -le 0) {
    throw "Fresh receiver heartbeat check has no valid baseline"
  }
  $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
  $lastStatus = $null
  $lastHeartbeat = $null
  do {
    $lastStatus = Get-PresentedMediaStatus $CastId
    $lastHeartbeat = Get-ReceiverHeartbeatEvidence $lastStatus
    $state = ([string](Get-ObjectValue $lastStatus "status" "")).ToLowerInvariant()
    $fresh = [long](Get-ObjectValue $lastHeartbeat "utcTicks" 0) -gt $baselineTicks
    $predicateMatched = $null -eq $Predicate -or [bool](& $Predicate $lastStatus)
    if ($fresh -and $state -eq $ExpectedState -and $predicateMatched) {
      return [pscustomobject][ordered]@{
        status = $lastStatus
        heartbeat = $lastHeartbeat
        afterHeartbeat = $AfterHeartbeat
        expectedState = $ExpectedState
        predicate = $PredicateDescription
      }
    }
    Start-Sleep -Milliseconds 350
  } while ((Get-Date) -lt $deadline)
  $lastState = ([string](Get-ObjectValue $lastStatus "status" "")).ToLowerInvariant()
  $lastPosition = [double](Get-ObjectValue $lastStatus "positionSeconds" 0)
  $lastHeartbeatRaw = [string](Get-ObjectValue $lastHeartbeat "raw" "")
  $baselineRaw = [string](Get-ObjectValue $AfterHeartbeat "raw" "")
  throw "No receiver heartbeat newer than $baselineRaw reported state=$ExpectedState ($PredicateDescription); last state=$lastState position=$lastPosition receiverUpdatedAt=$lastHeartbeatRaw"
}

function Invoke-MediaPlaybackControlCheck {
  param([string]$CastId)
  Write-Step "Verify exact media pause, seek, and resume controls"

  try {
    $pauseBefore = Get-PresentedMediaStatus $CastId
    $pauseBeforeHeartbeat = Get-ReceiverHeartbeatEvidence $pauseBefore
    $pauseResponse = Invoke-ExactCastControl $CastId "pause"
    $pauseResponseHeartbeat = Get-ReceiverHeartbeatEvidence $pauseResponse
    if ([long](Get-ObjectValue $pauseResponseHeartbeat "utcTicks" 0) -lt [long](Get-ObjectValue $pauseBeforeHeartbeat "utcTicks" 0)) {
      throw "Pause response receiver heartbeat regressed"
    }
    $pausedFirstObservation = Wait-FreshMediaHeartbeat $CastId $pauseResponseHeartbeat "paused" $null "receiver-confirmed pause" ([Math]::Min($WaitSeconds, 8))
    $pausedFirst = Get-ObjectValue $pausedFirstObservation "status"
    $pausedFirstHeartbeat = Get-ObjectValue $pausedFirstObservation "heartbeat"
    $pausedSecondObservation = Wait-FreshMediaHeartbeat $CastId $pausedFirstHeartbeat "paused" $null "second receiver-confirmed pause" ([Math]::Min($WaitSeconds, 8))
    $pausedSecond = Get-ObjectValue $pausedSecondObservation "status"
    $pausePositionFirst = [double](Get-ObjectValue $pausedFirst "positionSeconds" 0)
    $pausePositionSecond = [double](Get-ObjectValue $pausedSecond "positionSeconds" 0)
    $pauseDrift = [Math]::Abs($pausePositionSecond - $pausePositionFirst)
    if ($pauseDrift -gt 1.25) {
      throw "Pause receiver heartbeats were not stable: drift=$pauseDrift"
    }
    Add-Result "media.control.pause" "PASS" "Exact pause produced two fresh receiver heartbeats and stable media progress" @{ before = $pauseBefore; beforeHeartbeat = $pauseBeforeHeartbeat; response = $pauseResponse; responseHeartbeat = $pauseResponseHeartbeat; first = $pausedFirstObservation; second = $pausedSecondObservation; driftSeconds = [Math]::Round($pauseDrift, 3) }
  } catch {
    Add-Result "media.control.pause" "FAIL" "Exact pause was not confirmed by fresh receiver heartbeats and stable progress" ([string]$_.Exception.Message)
    Restore-MediaPlaybackBestEffort $CastId
    return
  }

  $currentPosition = [double](Get-ObjectValue $pausedSecond "positionSeconds" 0)
  $duration = [double](Get-ObjectValue $pausedSecond "durationSeconds" 0)
  if ($duration -gt 10) {
    if ($currentPosition + 5 -lt $duration - 2) {
      $seekTarget = $currentPosition + 5
    } else {
      $seekTarget = [Math]::Max(1, $currentPosition - 5)
    }
  } elseif ($duration -gt 3) {
    $seekTarget = [Math]::Min($duration - 1, [Math]::Max(1, $currentPosition + 2))
  } else {
    $seekTarget = $currentPosition + 5
  }
  if ([Math]::Abs($seekTarget - $currentPosition) -lt 1.5) {
    $seekTarget = [Math]::Max(0, $currentPosition - 3)
  }
  $seekTarget = [Math]::Round($seekTarget, 3)

  try {
    $seekBefore = Get-PresentedMediaStatus $CastId
    $seekBeforeHeartbeat = Get-ReceiverHeartbeatEvidence $seekBefore
    $seekResponse = Invoke-ExactCastControl $CastId "seek" $seekTarget
    $seekResponseHeartbeat = Get-ReceiverHeartbeatEvidence $seekResponse
    if ([long](Get-ObjectValue $seekResponseHeartbeat "utcTicks" 0) -lt [long](Get-ObjectValue $seekBeforeHeartbeat "utcTicks" 0)) {
      throw "Seek response receiver heartbeat regressed"
    }
    $seekPredicate = {
      param([object]$Candidate)
      return [Math]::Abs([double](Get-ObjectValue $Candidate "positionSeconds" 0) - $seekTarget) -le 2.5
    }.GetNewClosure()
    $seekObservation = Wait-FreshMediaHeartbeat $CastId $seekResponseHeartbeat "paused" $seekPredicate "position within 2.5 seconds of $seekTarget" ([Math]::Min($WaitSeconds, 10))
    Add-Result "media.control.seek" "PASS" "Exact seek was confirmed by a fresh receiver heartbeat at the requested position" @{ targetSeconds = $seekTarget; before = $seekBefore; beforeHeartbeat = $seekBeforeHeartbeat; response = $seekResponse; responseHeartbeat = $seekResponseHeartbeat; observed = $seekObservation }
  } catch {
    Add-Result "media.control.seek" "FAIL" "Exact seek was not confirmed by a fresh receiver heartbeat at the requested position" ([string]$_.Exception.Message)
    Restore-MediaPlaybackBestEffort $CastId
    return
  }

  try {
    $resumeBefore = Get-PresentedMediaStatus $CastId
    $resumeBeforeHeartbeat = Get-ReceiverHeartbeatEvidence $resumeBefore
    $resumeResponse = Invoke-ExactCastControl $CastId "resume"
    $resumeResponseHeartbeat = Get-ReceiverHeartbeatEvidence $resumeResponse
    if ([long](Get-ObjectValue $resumeResponseHeartbeat "utcTicks" 0) -lt [long](Get-ObjectValue $resumeBeforeHeartbeat "utcTicks" 0)) {
      throw "Resume response receiver heartbeat regressed"
    }
    $resumeFirstObservation = Wait-FreshMediaHeartbeat $CastId $resumeResponseHeartbeat "playing" $null "receiver-confirmed resume" ([Math]::Min($WaitSeconds, 8))
    $resumeFirst = Get-ObjectValue $resumeFirstObservation "status"
    $resumeFirstHeartbeat = Get-ObjectValue $resumeFirstObservation "heartbeat"
    $resumeStartPosition = [double](Get-ObjectValue $resumeFirst "positionSeconds" 0)
    $resumeProgressPredicate = {
      param([object]$Candidate)
      return [double](Get-ObjectValue $Candidate "positionSeconds" 0) - $resumeStartPosition -ge 1.0
    }.GetNewClosure()
    $resumeSecondObservation = Wait-FreshMediaHeartbeat $CastId $resumeFirstHeartbeat "playing" $resumeProgressPredicate "at least one second of receiver-reported progress" ([Math]::Min($WaitSeconds, 8))
    $resumeSecond = Get-ObjectValue $resumeSecondObservation "status"
    Add-Result "media.control.resume" "PASS" "Exact resume produced fresh receiver heartbeats and subsequent playback progress" @{ before = $resumeBefore; beforeHeartbeat = $resumeBeforeHeartbeat; response = $resumeResponse; responseHeartbeat = $resumeResponseHeartbeat; first = $resumeFirstObservation; second = $resumeSecondObservation; progressSeconds = [Math]::Round(([double](Get-ObjectValue $resumeSecond "positionSeconds" 0) - $resumeStartPosition), 3) }
  } catch {
    Add-Result "media.control.resume" "FAIL" "Exact resume was not confirmed by fresh receiver heartbeats and subsequent progress" ([string]$_.Exception.Message)
    Restore-MediaPlaybackBestEffort $CastId
  }
}

function Invoke-HandoffCheck {
  param(
    [ValidateSet("media", "page")]
    [string]$Mode,
    [string]$CastId,
    [string]$ReceiverKind,
    [object]$Display
  )
  if ($null -eq $Display) {
    Add-Result "$Mode.handoff" "SKIP" "$Mode handoff requires a second CAATV display; pass -HandoffDisplay when two displays are connected"
    return
  }
  $targetID = [string](Get-ObjectValue $Display "id" "")
  Write-Step ("Handoff {0} cast to {1}" -f $Mode, (Get-DisplayLabel $Display))
  $preStatus = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
  if (-not (Test-ActiveCastIdentity $preStatus $CastId)) {
    Add-Result "$Mode.handoff.status" "FAIL" "$Mode handoff was not sent because cast $CastId is no longer active" @{ expectedCastId = $CastId; actualCastId = Get-ObjectValue $preStatus "id" ""; status = $preStatus }
    Add-Result "$Mode.handoff.window" "FAIL" "$Mode handoff window cannot be attributed to cast $CastId because the active session changed before handoff" $preStatus
    return
  }
  $prePresentationSeq = [int](Get-ObjectValue $preStatus "presentationSeq" 0)
  $normalizedReceiverKind = $ReceiverKind.Trim().ToLowerInvariant()
  $tauriMedia = $Mode -eq "media" -and $normalizedReceiverKind -eq "tauri"
  $browserMedia = $Mode -eq "media" -and $normalizedReceiverKind -eq "browser"
  $pagePresentation = $Mode -eq "page"
  $sequenceRule = if ($tauriMedia) {
    "tauri-media-increase"
  } elseif ($browserMedia) {
    "browser-media-stable"
  } elseif ($pagePresentation) {
    "page-increase"
  } else {
    "unsupported-receiver"
  }
  $minimumPresentationSeq = if ($tauriMedia -or $pagePresentation) { $prePresentationSeq + 1 } else { $prePresentationSeq }
  $maximumPresentationSeq = if ($browserMedia) { $prePresentationSeq } else { [int]::MaxValue }
  $responseStatus = Invoke-CaatvJson "POST" "/api/cast/control" @{ id = $CastId; action = "handoff_display"; targetId = $targetID } 15
  $responseMatches = Test-ActiveCastIdentity $responseStatus $CastId
  $windowResult = Wait-WindowOnDisplay $Mode $ReceiverKind $Display $CastId -RequirePresented -MinimumPresentationSeq $minimumPresentationSeq -MaximumPresentationSeq $maximumPresentationSeq
  $verifiedStatus = Get-ObjectValue $windowResult "statusAfter" $responseStatus
  $sameCast = Test-ActiveCastIdentity $verifiedStatus $CastId
  $statusDisplay = Test-StatusDisplay $verifiedStatus $Display
  $verifiedPresentationSeq = [int](Get-ObjectValue $verifiedStatus "presentationSeq" 0)
  $sequenceValid = if ($tauriMedia -or $pagePresentation) {
    $verifiedPresentationSeq -gt $prePresentationSeq
  } elseif ($browserMedia) {
    $verifiedPresentationSeq -eq $prePresentationSeq
  } else {
    $false
  }
  $expectedStatusReceiverKind = if ($Mode -eq "page") { "" } else { $ReceiverKind }
  $presentationReady = Test-CastPresentationReady $verifiedStatus $CastId $Mode $Display $expectedStatusReceiverKind $minimumPresentationSeq $maximumPresentationSeq
  $sequenceEvidence = [pscustomobject][ordered]@{
    rule = $sequenceRule
    before = $prePresentationSeq
    minimum = $minimumPresentationSeq
    maximum = $maximumPresentationSeq
    actual = $verifiedPresentationSeq
    valid = $sequenceValid
  }
  if ($responseMatches -and $sameCast -and $sequenceValid -and $presentationReady -and [bool](Get-ObjectValue $statusDisplay "pass" $false)) {
    Add-Result "$Mode.handoff.status" "PASS" "$Mode handoff reached presented on the target display with the required presentation sequence rule" @{ sequence = $sequenceEvidence; before = $preStatus; response = $responseStatus; verifiedStatus = $verifiedStatus; display = $statusDisplay }
  } else {
    Add-Result "$Mode.handoff.status" "FAIL" "$Mode handoff did not reach an exact presented state with the required presentation sequence rule" @{ expectedCastId = $CastId; responseCastId = Get-ObjectValue $responseStatus "id" ""; actualCastId = Get-ObjectValue $verifiedStatus "id" ""; sequence = $sequenceEvidence; presentationReady = $presentationReady; display = $statusDisplay; response = $responseStatus; verifiedStatus = $verifiedStatus }
  }
  if ($sameCast -and $presentationReady -and [bool](Get-ObjectValue $windowResult "pass" $false)) {
    Add-Result "$Mode.handoff.window" "PASS" "$Mode has exactly one visible large cast window and it moved to $(Get-DisplayLabel $Display)" $windowResult
  } else {
    Add-Result "$Mode.handoff.window" "FAIL" "$Mode did not have exactly one presented cast window on $(Get-DisplayLabel $Display)" @{ expectedCastId = $CastId; actualCastId = Get-ObjectValue $verifiedStatus "id" ""; window = $windowResult }
  }
  if ($responseMatches -and $sameCast -and $presentationReady -and [bool](Get-ObjectValue $statusDisplay "pass" $false) -and [bool](Get-ObjectValue $windowResult "pass" $false)) {
    Register-NegativeCoordinateCoverage $Mode "handoff" $CastId $Display $verifiedStatus $windowResult
  }
  if ($Mode -eq "page") {
    Confirm-ManualCheck "$Mode.handoff.visible" "After handoff, is the real page visible on $(Get-DisplayLabel $Display), and can the phone touchpad click, scroll, and type in that dedicated page window?"
  } else {
    Confirm-ManualCheck "$Mode.handoff.visible" "Is the $Mode content visible on $(Get-DisplayLabel $Display), with no unrelated foreground window moved?"
  }
}

function Invoke-MediaAcceptance {
  if ($SkipMedia) {
    Add-Result "media" "SKIP" "Media acceptance was skipped by -SkipMedia"
    return
  }
  if ([string]::IsNullOrWhiteSpace($MediaUrl)) {
    Add-Result "media" "FAIL" "MediaUrl is empty; pass a reachable direct http/https media URL"
    return
  }

  Write-Step ("Start media cast on {0}" -f (Get-DisplayLabel $script:SelectedStartDisplay))
  $preTauriQuery = Get-TauriWindowSnapshot
  $script:PreTauriQuerySucceeded = [bool](Get-ObjectValue $preTauriQuery "querySucceeded" $false)
  $script:PreTauriWindow = Get-ObjectValue $preTauriQuery "window"
  if (-not $script:PreTauriQuerySucceeded) {
    if ($RequireTauriHidden) {
      Add-Result "media.tauri.precondition" "FAIL" "The required Tauri hidden-state precondition could not be verified because Win32_Process query failed" @{ error = Get-ObjectValue $preTauriQuery "error" }
    } else {
      Add-Result "media.tauri.precondition" "WARN" "Tauri pre-cast state could not be verified because Win32_Process query failed" @{ error = Get-ObjectValue $preTauriQuery "error" }
    }
  } elseif ($null -ne $script:PreTauriWindow) {
    $tauriHidden = -not [bool](Get-ObjectValue $script:PreTauriWindow "visible" $false) -or [bool](Get-ObjectValue $script:PreTauriWindow "minimized" $false)
    if ($tauriHidden) {
      Add-Result "media.tauri.precondition" "PASS" "Tauri is hidden or minimized before media start" $script:PreTauriWindow
      Confirm-ManualCheck "media.tauri.hidden-duration" "Was Tauri hidden or minimized for at least two minutes before this run?"
    } elseif ($RequireTauriHidden) {
      Add-Result "media.tauri.precondition" "FAIL" "Tauri is visible; hide it to the tray or minimize it before a -RequireTauriHidden run" $script:PreTauriWindow
    } else {
      Add-Result "media.tauri.precondition" "MANUAL" "Tauri is visible, so this run cannot prove recovery from tray/minimized state; hide it before the next run" $script:PreTauriWindow
    }
  } elseif ($RequireTauriHidden) {
    Add-Result "media.tauri.precondition" "FAIL" "No Tauri process/window was detected for the required hidden-shell recovery case"
  } else {
    Add-Result "media.tauri.precondition" "PASS" "No Tauri window was detected; this run covers the standalone browser receiver path"
  }
  $body = @{
    url = $MediaUrl
    title = "CAATV Windows acceptance media"
    source = "Windows acceptance script"
    mode = "media"
    receiverDisplayId = [string](Get-ObjectValue $script:SelectedStartDisplay "id" "")
  }
  $script:CastMayBeActive = $true
  $started = Invoke-CaatvJson "POST" "/api/cast/start" $body 20
  $castID = [string](Get-ObjectValue $started "id" "")
  if ([string]::IsNullOrWhiteSpace($castID)) {
    Add-Result "media.start" "FAIL" "Media start response has no cast id" $started
    Stop-CastSafely | Out-Null
    return
  }
  $ready = Wait-CastReady $castID "media"
  $status = Get-ObjectValue $ready "status"
  $sameCast = [bool](Get-ObjectValue $ready "matched" $false) -and [string](Get-ObjectValue $status "id" "") -eq $castID
  $state = ([string](Get-ObjectValue $status "status" "")).ToLowerInvariant()
  $errorMessage = [string](Get-ObjectValue $status "error" "")
  $initialPresentationReady = Test-CastPresentationReady $status $castID "media" $script:SelectedStartDisplay ([string](Get-ObjectValue $status "receiverKind" "")) ([int](Get-ObjectValue $status "presentationSeq" 0))
  if ($sameCast -and $initialPresentationReady -and $state -eq "playing" -and [string]::IsNullOrWhiteSpace($errorMessage)) {
    Add-Result "media.start" "PASS" "Media receiver reached exact presented playback" $status
  } else {
    Add-Result "media.start" "FAIL" "Cast $castID did not become presented and playing; use -MediaUrl with a reachable direct media URL if the public sample is blocked" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $status "id" ""; status = $status }
  }
  $receiverKind = ([string](Get-ObjectValue $status "receiverKind" "")).ToLowerInvariant()
  if (-not $sameCast) {
    Add-Result "media.owner" "FAIL" "Receiver ownership could not be verified for cast $castID" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $status "id" ""; status = $status }
  } elseif ($RequireTauriHidden -and $receiverKind -ne "tauri") {
    Add-Result "media.owner" "FAIL" "A -RequireTauriHidden run requires receiverKind=tauri; actual owner is $receiverKind" @{ receiverKind = $receiverKind }
  } elseif (@("tauri", "browser") -contains $receiverKind) {
    Add-Result "media.owner" "PASS" "Media receiver owner is $receiverKind" @{ receiverKind = $receiverKind }
  } else {
    Add-Result "media.owner" "FAIL" "Media receiver owner was not established" $status
  }
  $windowResult = Wait-WindowOnDisplay "media" $receiverKind $script:SelectedStartDisplay $castID -RequirePresented -MinimumPresentationSeq ([int](Get-ObjectValue $status "presentationSeq" 0))
  $verifiedStatus = Get-ObjectValue $windowResult "statusAfter" $status
  $verifiedSameCast = Test-ActiveCastIdentity $verifiedStatus $castID
  $verifiedReceiverKind = ([string](Get-ObjectValue $verifiedStatus "receiverKind" "")).ToLowerInvariant()
  $statusDisplay = Test-StatusDisplay $verifiedStatus $script:SelectedStartDisplay
  $verifiedPresentationReady = Test-CastPresentationReady $verifiedStatus $castID "media" $script:SelectedStartDisplay $receiverKind ([int](Get-ObjectValue $status "presentationSeq" 0))
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $statusDisplay "pass" $false)) {
    Add-Result "media.display.status" "PASS" "Media status still belongs to this cast and contains the selected display with exact bounds" $statusDisplay
  } else {
    Add-Result "media.display.status" "FAIL" "Media status no longer belongs to this cast or its display metadata is incorrect" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $verifiedStatus "id" ""; display = $statusDisplay; status = $verifiedStatus }
  }
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $windowResult "pass" $false)) {
    Add-Result "media.display.window" "PASS" "Exactly one visible large media window is presented on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  } else {
    Add-Result "media.display.window" "FAIL" "Media did not have exactly one presented large window on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  }
  if ($verifiedSameCast -and $verifiedReceiverKind -ne $receiverKind) {
    Add-Result "media.owner.stable" "FAIL" "Media receiver ownership changed while collecting window evidence" @{ expectedReceiverKind = $receiverKind; actualReceiverKind = $verifiedReceiverKind; status = $verifiedStatus }
  }
  if (-not $verifiedSameCast) {
    Add-Result "media.browser" "FAIL" "Browser ownership cannot be evaluated from another cast session" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $verifiedStatus "id" "" }
  } elseif ($verifiedReceiverKind -eq "browser") {
    Assert-BrowserExpectation "media.browser" $windowResult "Media receiver"
  } elseif ($verifiedReceiverKind -eq "tauri" -and $SkipPage) {
    Add-Result "media.browser" "SKIP" "Media is owned by Tauri and page acceptance is skipped, so Chromium is not required for this run"
  } elseif ($verifiedReceiverKind -eq "tauri") {
    Add-Result "media.browser" "PASS" "Media is owned by Tauri; Chromium selection is covered by the page test"
  } else {
    Add-Result "media.browser" "FAIL" "Media receiver kind is unknown, so browser ownership cannot be evaluated" $verifiedStatus
  }
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $statusDisplay "pass" $false) -and [bool](Get-ObjectValue $windowResult "pass" $false)) {
    Register-NegativeCoordinateCoverage "media" "start" $castID $script:SelectedStartDisplay $verifiedStatus $windowResult
  }
  $verifiedState = ([string](Get-ObjectValue $verifiedStatus "status" "")).ToLowerInvariant()
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $windowResult "pass" $false) -and $verifiedState -eq "playing") {
    Invoke-MediaPlaybackControlCheck $castID
  } else {
    Add-Result "media.controls" "FAIL" "Pause, seek, and resume checks were not started because exact presented playback with one unique receiver window was not established" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $verifiedStatus "id" ""; state = $verifiedState; presentationReady = $verifiedPresentationReady; window = $windowResult }
  }
  Confirm-ManualCheck "media.visible" "Is the sample visibly playing on $(Get-DisplayLabel $script:SelectedStartDisplay), with usable picture and sound?"

  Invoke-HandoffCheck "media" $castID $receiverKind $script:SelectedHandoffDisplay

  Write-Step "Stop media cast"
  $stopResult = Stop-CastSafely $castID "media"
  if ($RequireTauriHidden) {
    $finalMediaStatus = Get-ObjectValue $stopResult "preStatus"
    $finalOwner = ([string](Get-ObjectValue $finalMediaStatus "receiverKind" "")).ToLowerInvariant()
    if (
      [bool](Get-ObjectValue $stopResult "preflightSucceeded" $false) -and
      [bool](Get-ObjectValue $stopResult "expectedMatched" $false) -and
      (Test-ActiveCastIdentity $finalMediaStatus $castID) -and
      $finalOwner -eq "tauri"
    ) {
      Add-Result "media.owner.final" "PASS" "The final pre-stop snapshot still belongs to this cast and is owned by Tauri" $finalMediaStatus
    } else {
      Add-Result "media.owner.final" "FAIL" "A -RequireTauriHidden run must still belong to cast $castID with receiverKind=tauri in the final pre-stop snapshot" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $finalMediaStatus "id" ""; receiverKind = $finalOwner; status = $finalMediaStatus }
    }
  }
  $inactiveResult = Wait-CastInactive $castID
  $inactive = Get-ObjectValue $inactiveResult "status"
  if (
    [bool](Get-ObjectValue $stopResult "requestSucceeded" $false) -and
    [bool](Get-ObjectValue $stopResult "expectedMatched" $false) -and
    [bool](Get-ObjectValue $stopResult "cleanupAttempted" $false) -and
    [bool](Get-ObjectValue $inactiveResult "matched" $false) -and
    -not [bool](Get-ObjectValue $inactive "active" $true)
  ) {
    Add-Result "media.stop.status" "PASS" "The same media cast is inactive after stop" $inactive
  } else {
    Add-Result "media.stop.status" "FAIL" "Stop could not prove that the same media cast became inactive" @{ expectedCastId = $castID; stop = $stopResult; inactive = $inactiveResult }
  }
  Test-MediaStopRestoration $receiverKind $script:Displays
  Confirm-ManualCheck "media.stop.visible" "After stop, is there no full-screen media or idle cast window left over?"
}

function Invoke-PageAcceptance {
  if ($SkipPage) {
    Add-Result "page" "SKIP" "Page acceptance was skipped by -SkipPage"
    return
  }
  if ([string]::IsNullOrWhiteSpace($PageUrl)) {
    Add-Result "page" "FAIL" "PageUrl is empty; pass a reachable http/https page URL"
    return
  }

  Write-Step ("Start page cast on {0}" -f (Get-DisplayLabel $script:SelectedStartDisplay))
  $body = @{
    url = $PageUrl
    title = "CAATV Windows acceptance page"
    source = "Windows acceptance script"
    mode = "page"
    receiverDisplayId = [string](Get-ObjectValue $script:SelectedStartDisplay "id" "")
  }
  $script:CastMayBeActive = $true
  $started = Invoke-CaatvJson "POST" "/api/cast/start" $body 20
  $castID = [string](Get-ObjectValue $started "id" "")
  if ([string]::IsNullOrWhiteSpace($castID)) {
    Add-Result "page.start" "FAIL" "Page start response has no cast id" $started
    Stop-CastSafely | Out-Null
    return
  }
  $ready = Wait-CastReady $castID "page"
  $status = Get-ObjectValue $ready "status"
  $sameCast = [bool](Get-ObjectValue $ready "matched" $false) -and [string](Get-ObjectValue $status "id" "") -eq $castID
  $state = ([string](Get-ObjectValue $status "status" "")).ToLowerInvariant()
  $errorMessage = [string](Get-ObjectValue $status "error" "")
  $initialPresentationReady = Test-CastPresentationReady $status $castID "page" $script:SelectedStartDisplay "" ([int](Get-ObjectValue $status "presentationSeq" 0))
  if ($sameCast -and $initialPresentationReady -and $state -eq "loaded" -and [string]::IsNullOrWhiteSpace($errorMessage)) {
    Add-Result "page.start" "PASS" "Page cast opened its dedicated Chromium content window" $status
  } else {
    Add-Result "page.start" "FAIL" "Cast $castID did not reach the exact page presented state" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $status "id" ""; status = $status }
  }
  $windowResult = Wait-WindowOnDisplay "page" "browser" $script:SelectedStartDisplay $castID -RequirePresented -MinimumPresentationSeq ([int](Get-ObjectValue $status "presentationSeq" 0))
  $verifiedStatus = Get-ObjectValue $windowResult "statusAfter" $status
  $verifiedSameCast = Test-ActiveCastIdentity $verifiedStatus $castID
  $statusDisplay = Test-StatusDisplay $verifiedStatus $script:SelectedStartDisplay
  $verifiedPresentationReady = Test-CastPresentationReady $verifiedStatus $castID "page" $script:SelectedStartDisplay "" ([int](Get-ObjectValue $status "presentationSeq" 0))
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $statusDisplay "pass" $false)) {
    Add-Result "page.display.status" "PASS" "Page status still belongs to this cast and contains the selected display with exact bounds" $statusDisplay
  } else {
    Add-Result "page.display.status" "FAIL" "Page status no longer belongs to this cast or its display metadata is incorrect" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $verifiedStatus "id" ""; display = $statusDisplay; status = $verifiedStatus }
  }
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $windowResult "pass" $false)) {
    Add-Result "page.display.window" "PASS" "Exactly one visible large page window is presented on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  } else {
    Add-Result "page.display.window" "FAIL" "Page did not have exactly one presented large window on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  }
  if ($verifiedSameCast) {
    Assert-BrowserExpectation "page.browser" $windowResult "Page cast"
  } else {
    Add-Result "page.browser" "FAIL" "Browser ownership cannot be evaluated from another cast session" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $verifiedStatus "id" "" }
  }
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $statusDisplay "pass" $false) -and [bool](Get-ObjectValue $windowResult "pass" $false)) {
    Register-NegativeCoordinateCoverage "page" "start" $castID $script:SelectedStartDisplay $verifiedStatus $windowResult
  }
  Confirm-ManualCheck "page.visible" "Is the real page content full-screen on $(Get-DisplayLabel $script:SelectedStartDisplay), and can the phone touchpad click, scroll, and type in that dedicated page window?"

  Invoke-HandoffCheck "page" $castID "browser" $script:SelectedHandoffDisplay

  Write-Step "Stop page cast"
  $stopResult = Stop-CastSafely $castID "page"
  $inactiveResult = Wait-CastInactive $castID
  $inactive = Get-ObjectValue $inactiveResult "status"
  if (
    [bool](Get-ObjectValue $stopResult "requestSucceeded" $false) -and
    [bool](Get-ObjectValue $stopResult "expectedMatched" $false) -and
    [bool](Get-ObjectValue $stopResult "cleanupAttempted" $false) -and
    [bool](Get-ObjectValue $inactiveResult "matched" $false) -and
    -not [bool](Get-ObjectValue $inactive "active" $true)
  ) {
    Add-Result "page.stop.status" "PASS" "The same page cast is inactive after stop" $inactive
  } else {
    Add-Result "page.stop.status" "FAIL" "Stop could not prove that the same page cast became inactive" @{ expectedCastId = $castID; stop = $stopResult; inactive = $inactiveResult }
  }
  $pageQuery = Wait-ProfileProcessesGone "caatv-cast-page"
  $remaining = @((Get-ObjectValue $pageQuery "processes" @()))
  if (-not [bool](Get-ObjectValue $pageQuery "querySucceeded" $false)) {
    Add-Result "page.stop.process" "FAIL" "Dedicated page profile cleanup could not be verified because Win32_Process query failed" @{ error = Get-ObjectValue $pageQuery "error" }
  } elseif ($remaining.Count -eq 0) {
    Add-Result "page.stop.process" "PASS" "Dedicated page profile processes closed after stop"
  } else {
    Add-Result "page.stop.process" "FAIL" "Dedicated page profile processes remain after stop" @{ processIds = @($remaining | ForEach-Object { $_.ProcessId }) }
  }
  Confirm-ManualCheck "page.stop.visible" "After stop, is the dedicated page window gone with no full-screen residual window?"
}

function Invoke-FinalCleanupChecks {
  try {
    $finalStatus = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
    if (-not [bool](Get-ObjectValue $finalStatus "active" $true)) {
      Add-Result "final.status" "PASS" "Final cast status is inactive" $finalStatus
    } else {
      Add-Result "final.status" "FAIL" "Final cast status is still active" $finalStatus
    }
  } catch {
    Add-Result "final.status" "FAIL" "Final cast status could not be verified" ([string]$_.Exception.Message)
  }

  $finalReceiverQuery = Wait-ProfileProcessesGone "caatv-cast-receiver"
  $finalReceiverProcesses = @((Get-ObjectValue $finalReceiverQuery "processes" @()))
  if (-not [bool](Get-ObjectValue $finalReceiverQuery "querySucceeded" $false)) {
    Add-Result "final.receiver-process" "FAIL" "Final receiver profile cleanup could not be verified because Win32_Process query failed" @{ error = Get-ObjectValue $finalReceiverQuery "error" }
  } elseif ($finalReceiverProcesses.Count -eq 0) {
    Add-Result "final.receiver-process" "PASS" "No dedicated receiver profile process remains"
  } else {
    Add-Result "final.receiver-process" "FAIL" "Dedicated receiver profile processes remain at the end of the run" @{ processIds = @($finalReceiverProcesses | ForEach-Object { $_.ProcessId }) }
  }

  $finalPageQuery = Wait-ProfileProcessesGone "caatv-cast-page"
  $finalPageProcesses = @((Get-ObjectValue $finalPageQuery "processes" @()))
  if (-not [bool](Get-ObjectValue $finalPageQuery "querySucceeded" $false)) {
    Add-Result "final.page-process" "FAIL" "Final page profile cleanup could not be verified because Win32_Process query failed" @{ error = Get-ObjectValue $finalPageQuery "error" }
  } elseif ($finalPageProcesses.Count -eq 0) {
    Add-Result "final.page-process" "PASS" "No dedicated page profile process remains"
  } else {
    Add-Result "final.page-process" "FAIL" "Dedicated page profile processes remain at the end of the run" @{ processIds = @($finalPageProcesses | ForEach-Object { $_.ProcessId }) }
  }
}

function Get-WindowsBuildEvidence {
  $registry = $null
  $registryError = $null
  try {
    $registry = Get-ItemProperty -LiteralPath "HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion" -ErrorAction Stop
  } catch {
    $registryError = [string]$_.Exception.Message
  }
  return [pscustomobject][ordered]@{
    versionString = [Environment]::OSVersion.VersionString
    productName = [string](Get-ObjectValue $registry "ProductName" "")
    editionId = [string](Get-ObjectValue $registry "EditionID" "")
    displayVersion = [string](Get-ObjectValue $registry "DisplayVersion" "")
    releaseId = [string](Get-ObjectValue $registry "ReleaseId" "")
    currentBuild = [string](Get-ObjectValue $registry "CurrentBuildNumber" "")
    updateBuildRevision = Get-ObjectValue $registry "UBR"
    registryError = $registryError
  }
}

function Get-AcceptanceScriptEvidence {
  $path = $script:AcceptanceScriptPath
  $hash = ""
  $errorMessage = $null
  try {
    if ([string]::IsNullOrWhiteSpace($path)) {
      throw "Acceptance script path is unavailable"
    }
    $path = (Resolve-Path -LiteralPath $path -ErrorAction Stop).Path
    $hash = [string](Get-ObjectValue (Get-FileHash -LiteralPath $path -Algorithm SHA256 -ErrorAction Stop) "Hash" "")
  } catch {
    $errorMessage = [string]$_.Exception.Message
  }
  return [pscustomobject][ordered]@{
    path = $path
    sha256 = $hash
    error = $errorMessage
  }
}

function Get-BrowserBinaryEvidence {
  $evidence = @()
  foreach ($browser in $script:InstalledBrowsers) {
    $path = [string](Get-ObjectValue $browser "path" "")
    $fileVersion = ""
    $productVersion = ""
    $errorMessage = $null
    try {
      if ([string]::IsNullOrWhiteSpace($path) -or -not (Test-Path -LiteralPath $path -PathType Leaf)) {
        throw "Browser executable was not found at the recorded path"
      }
      $version = [Diagnostics.FileVersionInfo]::GetVersionInfo($path)
      $fileVersion = [string]$version.FileVersion
      $productVersion = [string]$version.ProductVersion
      if ([string]::IsNullOrWhiteSpace($fileVersion) -and [string]::IsNullOrWhiteSpace($productVersion)) {
        throw "Browser executable has no readable file or product version"
      }
    } catch {
      $errorMessage = [string]$_.Exception.Message
    }
    $evidence += [pscustomobject][ordered]@{
      name = Get-ObjectValue $browser "name" ""
      path = $path
      fileVersion = $fileVersion
      productVersion = $productVersion
      error = $errorMessage
    }
  }
  return @($evidence)
}

function Initialize-AcceptanceProvenance {
  if ($null -ne $script:ProvenanceStart) {
    return
  }
  $windowsBuild = Get-WindowsBuildEvidence
  $acceptanceScript = Get-AcceptanceScriptEvidence
  $browserBinaries = @(Get-BrowserBinaryEvidence)
  $script:ProvenanceStart = [pscustomobject][ordered]@{
    capturedAt = (Get-Date).ToString("o")
    windowsBuild = $windowsBuild
    acceptanceScript = $acceptanceScript
    browserBinaries = $browserBinaries
  }

  $buildNumber = [string](Get-ObjectValue $windowsBuild "currentBuild" "")
  $buildError = [string](Get-ObjectValue $windowsBuild "registryError" "")
  if (-not [string]::IsNullOrWhiteSpace($buildNumber) -and [string]::IsNullOrWhiteSpace($buildError)) {
    Add-Result "provenance.windows" "PASS" "Captured the Windows build before acceptance actions" $windowsBuild
  } else {
    Add-Result "provenance.windows" "WARN" "Windows build provenance is incomplete" $windowsBuild
  }

  $startHash = [string](Get-ObjectValue $acceptanceScript "sha256" "")
  $startHashError = [string](Get-ObjectValue $acceptanceScript "error" "")
  if (-not [string]::IsNullOrWhiteSpace($startHash) -and [string]::IsNullOrWhiteSpace($startHashError)) {
    Add-Result "provenance.script-start" "PASS" "Captured the acceptance script SHA256 before acceptance actions" $acceptanceScript
  } else {
    Add-Result "provenance.script-start" "FAIL" "The acceptance script SHA256 could not be captured before acceptance actions" $acceptanceScript
  }

  $invalidBrowserEvidence = @($browserBinaries | Where-Object {
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "error" "")) -or
    [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "path" "")) -or
    (
      [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "fileVersion" "")) -and
      [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "productVersion" ""))
    )
  })
  $usableBrowserEvidence = @($browserBinaries | Where-Object {
    [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "error" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "path" "")) -and
    (
      -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "fileVersion" "")) -or
      -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "productVersion" ""))
    )
  })
  $expectedEvidence = if ($ExpectedBrowser -eq "auto") {
    @()
  } else {
    @($usableBrowserEvidence | Where-Object { [string](Get-ObjectValue $_ "name" "") -eq $ExpectedBrowser })
  }
  $browserStrictlyRequired = -not $SkipPage
  $browserMayBeRequired = -not ($SkipPage -and $RequireTauriHidden)
  if ($browserBinaries.Count -eq 0) {
    if ($browserStrictlyRequired -or $ExpectedBrowser -ne "auto") {
      Add-Result "provenance.browser" "FAIL" "No required browser binary was available for path and version provenance"
    } elseif ($browserMayBeRequired) {
      Add-Result "provenance.browser" "WARN" "No browser binary provenance is available; this media-only run must use Tauri to be complete"
    } else {
      Add-Result "provenance.browser" "PASS" "Browser binary provenance is not required for this strict Tauri-only run"
    }
  } elseif ($ExpectedBrowser -ne "auto" -and $expectedEvidence.Count -eq 0) {
    Add-Result "provenance.browser" "FAIL" "The expected browser does not have complete path and version provenance" @{ expectedBrowser = $ExpectedBrowser; evidence = $browserBinaries }
  } elseif ($usableBrowserEvidence.Count -eq 0 -and $browserMayBeRequired) {
    Add-Result "provenance.browser" "FAIL" "No potentially required browser has complete path and version provenance" $browserBinaries
  } elseif ($invalidBrowserEvidence.Count -gt 0) {
    Add-Result "provenance.browser" "WARN" "Some detected browser binaries have incomplete path or version provenance" @{ usable = $usableBrowserEvidence; invalid = $invalidBrowserEvidence }
  } else {
    Add-Result "provenance.browser" "PASS" "Captured browser binary paths and versions before acceptance actions" $browserBinaries
  }
}

function Complete-AcceptanceProvenance {
  if ($script:ProvenanceFinalized) {
    return
  }
  $script:ProvenanceFinalized = $true
  $endScript = Get-AcceptanceScriptEvidence
  $script:ProvenanceEnd = [pscustomobject][ordered]@{
    capturedAt = (Get-Date).ToString("o")
    acceptanceScript = $endScript
  }
  $startScript = Get-ObjectValue $script:ProvenanceStart "acceptanceScript"
  $startHash = ([string](Get-ObjectValue $startScript "sha256" "")).Trim().ToUpperInvariant()
  $endHash = ([string](Get-ObjectValue $endScript "sha256" "")).Trim().ToUpperInvariant()
  $startError = [string](Get-ObjectValue $startScript "error" "")
  $endError = [string](Get-ObjectValue $endScript "error" "")
  if ([string]::IsNullOrWhiteSpace($startHash) -or -not [string]::IsNullOrWhiteSpace($startError)) {
    Add-Result "provenance.script-integrity" "FAIL" "The run cannot prove script integrity because the starting SHA256 is missing" @{ start = $startScript; end = $endScript }
  } elseif ([string]::IsNullOrWhiteSpace($endHash) -or -not [string]::IsNullOrWhiteSpace($endError)) {
    Add-Result "provenance.script-integrity" "FAIL" "The ending acceptance script SHA256 could not be captured" @{ start = $startScript; end = $endScript }
  } elseif ($startHash -ne $endHash) {
    Add-Result "provenance.script-integrity" "FAIL" "The acceptance script changed while the run was in progress" @{ start = $startScript; end = $endScript }
  } else {
    Add-Result "provenance.script-integrity" "PASS" "The acceptance script SHA256 remained unchanged for the full run" @{ start = $startScript; end = $endScript }
  }
}

function Write-Report {
  $passCount = @($script:Results | Where-Object { $_.status -eq "PASS" }).Count
  $failCount = @($script:Results | Where-Object { $_.status -eq "FAIL" }).Count
  $warnCount = @($script:Results | Where-Object { $_.status -eq "WARN" }).Count
  $incompleteCount = @($script:Results | Where-Object { $_.status -in @("WARN", "MANUAL", "SKIP") }).Count
  $report = [pscustomobject][ordered]@{
    generatedAt = (Get-Date).ToString("o")
    computer = [Environment]::MachineName
    powershell = [string]$PSVersionTable.PSVersion
    provenanceStart = $script:ProvenanceStart
    provenanceEnd = $script:ProvenanceEnd
    windowsBuild = Get-ObjectValue $script:ProvenanceStart "windowsBuild"
    acceptanceScript = Get-ObjectValue $script:ProvenanceStart "acceptanceScript"
    baseUrl = $BaseUrl
    hostId = Get-ObjectValue $script:Bootstrap "hostId" ""
    hostDeviceName = Get-ObjectValue $script:Bootstrap "deviceName" ""
    mediaUrl = $MediaUrl
    pageUrl = $PageUrl
    expectedBrowser = $ExpectedBrowser
    installedBrowsers = $script:InstalledBrowsers
    browserBinaries = Get-ObjectValue $script:ProvenanceStart "browserBinaries" @()
    displays = $script:Displays
    selectedStartDisplay = $script:SelectedStartDisplay
    selectedHandoffDisplay = $script:SelectedHandoffDisplay
    nonInteractive = [bool]$NonInteractive
    skipMedia = [bool]$SkipMedia
    skipPage = [bool]$SkipPage
    requireTauriHidden = [bool]$RequireTauriHidden
    requireNegativeCoordinates = [bool]$RequireNegativeCoordinates
    summary = [pscustomobject]@{
      pass = $passCount
      fail = $failCount
      warning = $warnCount
      incomplete = $incompleteCount
    }
    results = $script:Results
    fatalError = $script:FatalError
  }
  $parent = Split-Path -Parent $ReportPath
  if (-not [string]::IsNullOrWhiteSpace($parent) -and -not (Test-Path -LiteralPath $parent)) {
    New-Item -ItemType Directory -Path $parent -Force | Out-Null
  }
  $reportJson = $report | ConvertTo-Json -Depth 12
  $utf8NoBom = New-Object Text.UTF8Encoding($false)
  [IO.File]::WriteAllText($ReportPath, $reportJson, $utf8NoBom)
  Write-Host ""
  Write-Host "CAATV Windows cast acceptance summary" -ForegroundColor Cyan
  Write-Host "  PASS=$passCount FAIL=$failCount WARN=$warnCount INCOMPLETE=$incompleteCount"
  Write-Host "  Report: $ReportPath"
  if ($failCount -gt 0) {
    return 1
  }
  if ($incompleteCount -gt 0) {
    return 2
  }
  return 0
}

try {
  if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw "This acceptance script must run on a real Windows desktop"
  }
  $script:InstalledBrowsers = @(Find-InstalledChromiumBrowsers)
  Initialize-AcceptanceProvenance
  if ($SkipMedia -and $SkipPage) {
    throw "SkipMedia and SkipPage cannot both be set"
  }

  Initialize-WindowInspector
  Write-Step "Read CAATV bootstrap from $BaseUrl"
  $script:Bootstrap = Invoke-CaatvJson "GET" "/api/bootstrap" $null 10
  $platform = ([string](Get-ObjectValue $script:Bootstrap "platform" "")).ToLowerInvariant()
  $executor = ([string](Get-ObjectValue $script:Bootstrap "executor" "")).ToLowerInvariant()
  if ($platform -ne "windows" -or $executor -ne "windows") {
    throw "CAATV must report platform=windows and executor=windows; got platform=$platform executor=$executor"
  }
  Add-Result "host.windows" "PASS" "CAATV is running with the Windows executor" @{ platform = $platform; executor = $executor }

  $script:Displays = @((Get-ObjectValue $script:Bootstrap "displays" @()))
  Select-Displays $script:Displays
  Write-Step "Detected displays"
  foreach ($display in $script:Displays) {
    Write-Detail (Get-DisplayLabel $display)
  }
  Write-Detail ("Start target: {0}" -f (Get-DisplayLabel $script:SelectedStartDisplay))
  Write-Detail ("Handoff target: {0}" -f (Get-DisplayLabel $script:SelectedHandoffDisplay))
  Add-Result "display.enumeration" "PASS" "CAATV returned $($script:Displays.Count) display(s)" $script:Displays

  $script:NegativeDisplays = @($script:Displays | Where-Object {
    [int](Get-ObjectValue $_ "x" 0) -lt 0 -or [int](Get-ObjectValue $_ "y" 0) -lt 0
  })
  if ($script:NegativeDisplays.Count -gt 0) {
    $startIsNegative = (
      [int](Get-ObjectValue $script:SelectedStartDisplay "x" 0) -lt 0 -or
      [int](Get-ObjectValue $script:SelectedStartDisplay "y" 0) -lt 0
    )
    $handoffIsNegative = $null -ne $script:SelectedHandoffDisplay -and (
      [int](Get-ObjectValue $script:SelectedHandoffDisplay "x" 0) -lt 0 -or
      [int](Get-ObjectValue $script:SelectedHandoffDisplay "y" 0) -lt 0
    )
    $selectedNegative = $startIsNegative -or $handoffIsNegative
    if ($selectedNegative) {
      Add-Result "display.negative-selection" "PASS" "A negative-coordinate display is selected as a candidate; actual coverage still requires same-session status and window evidence" $script:NegativeDisplays
    } else {
      Add-Result "display.negative-selection" "WARN" "Negative-coordinate display(s) are connected, but neither the selected start nor handoff target uses one" $script:NegativeDisplays
    }
  } else {
    Add-Result "display.negative-selection" "SKIP" "No negative-coordinate display is connected for selection"
  }

  if ($null -eq $script:SelectedHandoffDisplay) {
    Add-Result "display.handoff-target" "SKIP" "Only one display is available; a real handoff test requires a second connected display or -HandoffDisplay"
  } else {
    Add-Result "display.handoff-target" "PASS" "Handoff target selected: $(Get-DisplayLabel $script:SelectedHandoffDisplay)"
  }

  if ($script:InstalledBrowsers.Count -eq 0) {
    if (-not $SkipPage) {
      throw "No supported Chromium browser was found in the standard Chrome/Edge/Brave/Chromium install paths required by page acceptance"
    }
    if ($RequireTauriHidden) {
      Add-Result "browser.requirement" "PASS" "Chromium is not required because this run skips page acceptance and strictly requires the Tauri media receiver"
    } else {
      Add-Result "browser.installed" "WARN" "No supported Chromium browser was found; this media-only run can continue only if Tauri becomes the receiver owner"
    }
  } else {
    Add-Result "browser.installed" "PASS" "Detected supported browser(s): $((@($script:InstalledBrowsers | ForEach-Object { $_.name })) -join ', ')" $script:InstalledBrowsers
  }
  if (-not $SkipPage -and $ExpectedBrowser -ne "auto" -and -not @($script:InstalledBrowsers | Where-Object { $_.name -eq $ExpectedBrowser })) {
    Add-Result "browser.expected-installed" "FAIL" "Expected browser $ExpectedBrowser was not found in a standard install path" $script:InstalledBrowsers
  }

  Write-Step "Reset any active cast before the acceptance run"
  Stop-CastSafely | Out-Null
  Wait-CastInactive | Out-Null

  try {
    Invoke-MediaAcceptance
  } catch {
    Add-Result "media.unhandled" "FAIL" "Media acceptance phase aborted" ([string]$_.Exception.Message)
    Stop-CastSafely | Out-Null
  }
  try {
    Invoke-PageAcceptance
  } catch {
    Add-Result "page.unhandled" "FAIL" "Page acceptance phase aborted" ([string]$_.Exception.Message)
    Stop-CastSafely | Out-Null
  }

} catch {
  $script:FatalError = [string]$_.Exception.Message
  Add-Result "fatal" "FAIL" "Acceptance run aborted: $($script:FatalError)"
} finally {
  try {
    if ($null -ne $script:Bootstrap) {
      Complete-NegativeCoordinateAssessment
    }
    if ($script:CastMayBeActive -or $null -ne $script:Bootstrap) {
      Write-Step "Best-effort final cast stop"
      Stop-CastSafely | Out-Null
    }
    if ($null -ne $script:Bootstrap) {
      Invoke-FinalCleanupChecks
    }
  } catch {
    Add-Result "final.cleanup.unhandled" "FAIL" "Final cleanup checks aborted unexpectedly" ([string]$_.Exception.Message)
  }
  try {
    Complete-AcceptanceProvenance
  } catch {
    Add-Result "provenance.script-integrity" "FAIL" "Script integrity verification aborted unexpectedly" ([string]$_.Exception.Message)
  }
}

$exitCode = Write-Report
exit $exitCode
