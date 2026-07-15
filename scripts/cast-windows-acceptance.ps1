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
$script:CimWarningShown = $false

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
      if (Test-Path -LiteralPath $path) {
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
    return @(
      Get-CimInstance Win32_Process -ErrorAction Stop |
        Where-Object {
          $_.Name -match "^(chrome|msedge|brave|chromium)\.exe$" -and
          -not [string]::IsNullOrWhiteSpace($_.CommandLine) -and
          $_.CommandLine.IndexOf($profilePath, [StringComparison]::OrdinalIgnoreCase) -ge 0
        }
    )
  } catch {
    if (-not $script:CimWarningShown) {
      Add-Result "process.cim" "WARN" "Win32_Process query failed; process and window checks are incomplete" ([string]$_.Exception.Message)
      $script:CimWarningShown = $true
    }
    return @()
  }
}

function Get-CimProcessesByName {
  param([string]$NamePattern)
  try {
    return @(
      Get-CimInstance Win32_Process -ErrorAction Stop |
        Where-Object { $_.Name -match $NamePattern }
    )
  } catch {
    if (-not $script:CimWarningShown) {
      Add-Result "process.cim" "WARN" "Win32_Process query failed; process and window checks are incomplete" ([string]$_.Exception.Message)
      $script:CimWarningShown = $true
    }
    return @()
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
  if ($path -like "*\microsoft\edge\*") {
    return "msedge"
  }
  if ($path -like "*\bravesoftware\brave-browser\*") {
    return "brave"
  }
  if ($path -like "*\chromium\*") {
    return "chromium"
  }
  if ($path -like "*\google\chrome\*") {
    return "chrome"
  }
  return $name
}

function Get-CastWindows {
  param(
    [ValidateSet("media", "page")]
    [string]$Mode,
    [string]$ReceiverKind = ""
  )
  if ($Mode -eq "page") {
    return @(Get-ProcessWindows (Get-CimProcessesByProfile "caatv-cast-page") "page")
  }
  if ($ReceiverKind -eq "tauri") {
    return @(Get-ProcessWindows (Get-CimProcessesByName "^caatv-desktop-shell\.exe$") "tauri")
  }
  return @(Get-ProcessWindows (Get-CimProcessesByProfile "caatv-cast-receiver") "receiver")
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
    if ($id -eq $CastId) {
      if ($status -eq "error") {
        return $last
      }
      if ($Mode -eq "page" -and $status -eq "loaded") {
        return $last
      }
      if ($Mode -eq "media" -and @("loaded", "playing", "paused") -contains $status) {
        return $last
      }
    }
    Start-Sleep -Milliseconds 500
  } while ((Get-Date) -lt $deadline)
  return $last
}

function Wait-WindowOnDisplay {
  param(
    [ValidateSet("media", "page")]
    [string]$Mode,
    [string]$ReceiverKind,
    [object]$Display
  )
  $deadline = (Get-Date).AddSeconds($WaitSeconds)
  $lastWindows = @()
  $best = $null
  do {
    $lastWindows = @(Get-CastWindows $Mode $ReceiverKind)
    foreach ($window in $lastWindows) {
      $assessment = Test-WindowOnDisplay $window $Display
      if ([bool](Get-ObjectValue $assessment "pass" $false)) {
        return [pscustomobject]@{ pass = $true; assessment = $assessment; windows = $lastWindows }
      }
      if ($null -eq $best -or [double](Get-ObjectValue $assessment "coverage" 0) -gt [double](Get-ObjectValue $best "coverage" 0)) {
        $best = $assessment
      }
    }
    Start-Sleep -Milliseconds 400
  } while ((Get-Date) -lt $deadline)
  return [pscustomobject]@{ pass = $false; assessment = $best; windows = $lastWindows }
}

function Wait-CastInactive {
  $deadline = (Get-Date).AddSeconds([Math]::Min($WaitSeconds, 15))
  $last = $null
  do {
    $last = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
    if (-not [bool](Get-ObjectValue $last "active" $false)) {
      return $last
    }
    Start-Sleep -Milliseconds 350
  } while ((Get-Date) -lt $deadline)
  return $last
}

function Wait-ProfileProcessesGone {
  param([string]$ProfileLeaf)
  $deadline = (Get-Date).AddSeconds(8)
  $remaining = @()
  do {
    $remaining = @(Get-CimProcessesByProfile $ProfileLeaf)
    if ($remaining.Count -eq 0) {
      return @()
    }
    Start-Sleep -Milliseconds 400
  } while ((Get-Date) -lt $deadline)
  return @($remaining)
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
  try {
    Invoke-CaatvJson "POST" "/api/cast/stop" @{} 10 | Out-Null
    $script:CastMayBeActive = $false
    return $true
  } catch {
    Add-Result "cleanup.stop" "FAIL" "CAATV cast stop request failed" ([string]$_.Exception.Message)
    return $false
  }
}

function Get-TauriWindowSnapshot {
  $windows = @(Get-CastWindows "media" "tauri")
  return Get-LargestWindow $windows
}

function Test-MediaStopRestoration {
  param(
    [string]$ReceiverKind,
    [object[]]$Displays
  )
  Start-Sleep -Seconds 2
  if ($ReceiverKind -eq "tauri") {
    $after = Get-TauriWindowSnapshot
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

  $receiverProcesses = @(Get-CimProcessesByProfile "caatv-cast-receiver")
  $receiverWindows = @(Get-ProcessWindows $receiverProcesses "receiver")
  $visible = @($receiverWindows | Where-Object { [bool](Get-ObjectValue $_ "visible" $false) -and -not [bool](Get-ObjectValue $_ "minimized" $false) })
  if ($visible.Count -eq 0) {
    Add-Result "media.stop.window" "PASS" "No visible standalone receiver window remains after stop" @{ profileProcesses = $receiverProcesses.Count }
  } else {
    Add-Result "media.stop.window" "FAIL" "A visible standalone receiver window remains after stop" @{ windows = $visible; profileProcesses = $receiverProcesses.Count }
  }
  if ($receiverProcesses.Count -gt 0) {
    Add-Result "media.stop.process" "FAIL" "The dedicated receiver profile still has $($receiverProcesses.Count) process(es) after stop" @{ processIds = @($receiverProcesses | ForEach-Object { $_.ProcessId }) }
  } else {
    Add-Result "media.stop.process" "PASS" "No standalone receiver profile process remains after stop"
  }
}

function Invoke-HandoffCheck {
  param(
    [ValidateSet("media", "page")]
    [string]$Mode,
    [string]$ReceiverKind,
    [object]$Display
  )
  if ($null -eq $Display) {
    Add-Result "$Mode.handoff" "SKIP" "$Mode handoff requires a second CAATV display; pass -HandoffDisplay when two displays are connected"
    return
  }
  $targetID = [string](Get-ObjectValue $Display "id" "")
  Write-Step ("Handoff {0} cast to {1}" -f $Mode, (Get-DisplayLabel $Display))
  $status = Invoke-CaatvJson "POST" "/api/cast/control" @{ action = "handoff_display"; targetId = $targetID } 15
  $statusDisplay = Test-StatusDisplay $status $Display
  if ([bool](Get-ObjectValue $statusDisplay "pass" $false)) {
    Add-Result "$Mode.handoff.status" "PASS" "$Mode handoff status contains the target display and exact bounds" $statusDisplay
  } else {
    Add-Result "$Mode.handoff.status" "FAIL" "$Mode handoff status does not match the target display" $statusDisplay
  }
  $windowResult = Wait-WindowOnDisplay $Mode $ReceiverKind $Display
  if ([bool](Get-ObjectValue $windowResult "pass" $false)) {
    Add-Result "$Mode.handoff.window" "PASS" "$Mode window moved to $(Get-DisplayLabel $Display)" $windowResult
  } else {
    Add-Result "$Mode.handoff.window" "FAIL" "$Mode window was not detected on $(Get-DisplayLabel $Display)" $windowResult
  }
  Confirm-ManualCheck "$Mode.handoff.visible" "Is the $Mode content visible on $(Get-DisplayLabel $Display), with no unrelated foreground window moved?"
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
  $script:PreTauriWindow = Get-TauriWindowSnapshot
  if ($null -ne $script:PreTauriWindow) {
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
  $status = Wait-CastReady $castID "media"
  $state = ([string](Get-ObjectValue $status "status" "")).ToLowerInvariant()
  $errorMessage = [string](Get-ObjectValue $status "error" "")
  if (@("loaded", "playing", "paused") -contains $state -and [string]::IsNullOrWhiteSpace($errorMessage)) {
    Add-Result "media.start" "PASS" "Media receiver reached $state" $status
  } else {
    Add-Result "media.start" "FAIL" "Media receiver did not become healthy; use -MediaUrl with a reachable direct media URL if the public sample is blocked" $status
  }
  $receiverKind = ([string](Get-ObjectValue $status "receiverKind" "")).ToLowerInvariant()
  if (@("tauri", "browser") -contains $receiverKind) {
    Add-Result "media.owner" "PASS" "Media receiver owner is $receiverKind" @{ receiverKind = $receiverKind }
  } else {
    Add-Result "media.owner" "FAIL" "Media receiver owner was not established" $status
  }
  $statusDisplay = Test-StatusDisplay $status $script:SelectedStartDisplay
  if ([bool](Get-ObjectValue $statusDisplay "pass" $false)) {
    Add-Result "media.display.status" "PASS" "Media status contains the selected display and exact bounds" $statusDisplay
  } else {
    Add-Result "media.display.status" "FAIL" "Media status display metadata is incomplete or incorrect" $statusDisplay
  }
  $windowResult = Wait-WindowOnDisplay "media" $receiverKind $script:SelectedStartDisplay
  if ([bool](Get-ObjectValue $windowResult "pass" $false)) {
    Add-Result "media.display.window" "PASS" "Media window is visible on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  } else {
    Add-Result "media.display.window" "FAIL" "Media window was not detected on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  }
  if ($receiverKind -eq "browser") {
    Assert-BrowserExpectation "media.browser" $windowResult "Media receiver"
  } else {
    Add-Result "media.browser" "PASS" "Media is owned by Tauri; Chromium selection is covered by the page test"
  }
  Confirm-ManualCheck "media.visible" "Is the sample visibly playing on $(Get-DisplayLabel $script:SelectedStartDisplay), with usable picture and sound?"

  Invoke-HandoffCheck "media" $receiverKind $script:SelectedHandoffDisplay

  Write-Step "Stop media cast"
  if (Stop-CastSafely) {
    $inactive = Wait-CastInactive
    if (-not [bool](Get-ObjectValue $inactive "active" $true)) {
      Add-Result "media.stop.status" "PASS" "Media cast status is inactive after stop" $inactive
    } else {
      Add-Result "media.stop.status" "FAIL" "Media cast remained active after stop" $inactive
    }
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
  $status = Wait-CastReady $castID "page"
  $state = ([string](Get-ObjectValue $status "status" "")).ToLowerInvariant()
  $errorMessage = [string](Get-ObjectValue $status "error" "")
  if ($state -eq "loaded" -and [string]::IsNullOrWhiteSpace($errorMessage)) {
    Add-Result "page.start" "PASS" "Page cast opened its dedicated Chromium content window" $status
  } else {
    Add-Result "page.start" "FAIL" "Page cast did not reach loaded state" $status
  }
  $statusDisplay = Test-StatusDisplay $status $script:SelectedStartDisplay
  if ([bool](Get-ObjectValue $statusDisplay "pass" $false)) {
    Add-Result "page.display.status" "PASS" "Page status contains the selected display and exact bounds" $statusDisplay
  } else {
    Add-Result "page.display.status" "FAIL" "Page status display metadata is incomplete or incorrect" $statusDisplay
  }
  $windowResult = Wait-WindowOnDisplay "page" "browser" $script:SelectedStartDisplay
  if ([bool](Get-ObjectValue $windowResult "pass" $false)) {
    Add-Result "page.display.window" "PASS" "Page content window is visible on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  } else {
    Add-Result "page.display.window" "FAIL" "Page content window was not detected on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  }
  Assert-BrowserExpectation "page.browser" $windowResult "Page cast"
  Confirm-ManualCheck "page.visible" "Is the real page content (not only a CAATV status screen) full-screen on $(Get-DisplayLabel $script:SelectedStartDisplay)?"

  Invoke-HandoffCheck "page" "browser" $script:SelectedHandoffDisplay

  Write-Step "Stop page cast"
  if (Stop-CastSafely) {
    $inactive = Wait-CastInactive
    if (-not [bool](Get-ObjectValue $inactive "active" $true)) {
      Add-Result "page.stop.status" "PASS" "Page cast status is inactive after stop" $inactive
    } else {
      Add-Result "page.stop.status" "FAIL" "Page cast remained active after stop" $inactive
    }
  }
  $remaining = @(Wait-ProfileProcessesGone "caatv-cast-page")
  if ($remaining.Count -eq 0) {
    Add-Result "page.stop.process" "PASS" "Dedicated page profile processes closed after stop"
  } else {
    Add-Result "page.stop.process" "FAIL" "Dedicated page profile processes remain after stop" @{ processIds = @($remaining | ForEach-Object { $_.ProcessId }) }
  }
  Confirm-ManualCheck "page.stop.visible" "After stop, is the dedicated page window gone with no full-screen residual window?"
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
    baseUrl = $BaseUrl
    mediaUrl = $MediaUrl
    pageUrl = $PageUrl
    expectedBrowser = $ExpectedBrowser
    installedBrowsers = $script:InstalledBrowsers
    displays = $script:Displays
    selectedStartDisplay = $script:SelectedStartDisplay
    selectedHandoffDisplay = $script:SelectedHandoffDisplay
    nonInteractive = [bool]$NonInteractive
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
  $report | ConvertTo-Json -Depth 12 | Set-Content -LiteralPath $ReportPath -Encoding UTF8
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

  $negativeDisplays = @($script:Displays | Where-Object {
    [int](Get-ObjectValue $_ "x" 0) -lt 0 -or [int](Get-ObjectValue $_ "y" 0) -lt 0
  })
  if ($negativeDisplays.Count -gt 0) {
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
      Add-Result "display.negative" "PASS" "A negative-coordinate display was detected and selected for handoff" $negativeDisplays
    } else {
      Add-Result "display.negative" "WARN" "Negative-coordinate display(s) exist but the requested handoff target is different" $negativeDisplays
    }
  } elseif ($RequireNegativeCoordinates) {
    Add-Result "display.negative" "FAIL" "No negative-coordinate display is connected; this required case cannot be automated"
  } else {
    Add-Result "display.negative" "SKIP" "No negative-coordinate display is connected; reconnect/rearrange a secondary display or use -RequireNegativeCoordinates for a strict run"
  }

  if ($null -eq $script:SelectedHandoffDisplay) {
    Add-Result "display.handoff-target" "SKIP" "Only one display is available; a real handoff test requires a second connected display or -HandoffDisplay"
  } else {
    Add-Result "display.handoff-target" "PASS" "Handoff target selected: $(Get-DisplayLabel $script:SelectedHandoffDisplay)"
  }

  $script:InstalledBrowsers = @(Find-InstalledChromiumBrowsers)
  if ($script:InstalledBrowsers.Count -eq 0) {
    throw "No supported Chromium browser was found in the standard Chrome/Edge/Brave/Chromium install paths"
  }
  Add-Result "browser.installed" "PASS" "Detected supported browser(s): $((@($script:InstalledBrowsers | ForEach-Object { $_.name })) -join ', ')" $script:InstalledBrowsers
  if ($ExpectedBrowser -ne "auto" -and -not @($script:InstalledBrowsers | Where-Object { $_.name -eq $ExpectedBrowser })) {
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

  $finalStatus = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
  if (-not [bool](Get-ObjectValue $finalStatus "active" $true)) {
    Add-Result "final.status" "PASS" "Final cast status is inactive" $finalStatus
  } else {
    Add-Result "final.status" "FAIL" "Final cast status is still active" $finalStatus
  }
  $finalPageProcesses = @(Get-CimProcessesByProfile "caatv-cast-page")
  if ($finalPageProcesses.Count -eq 0) {
    Add-Result "final.page-process" "PASS" "No dedicated page profile process remains"
  } else {
    Add-Result "final.page-process" "FAIL" "Dedicated page profile processes remain at the end of the run" @{ processIds = @($finalPageProcesses | ForEach-Object { $_.ProcessId }) }
  }
} catch {
  $script:FatalError = [string]$_.Exception.Message
  Add-Result "fatal" "FAIL" "Acceptance run aborted: $($script:FatalError)"
} finally {
  if ($script:CastMayBeActive -or $null -ne $script:Bootstrap) {
    Write-Step "Best-effort final cast stop"
    Stop-CastSafely | Out-Null
  }
}

$exitCode = Write-Report
exit $exitCode
