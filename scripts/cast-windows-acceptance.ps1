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
  [string]$MediaUrl = "https://download.blender.org/peach/bigbuckbunny_movies/BigBuckBunny_320x180.mp4",
  [string]$PageUrl = "",
  [string]$StartDisplay = "",
  [string]$HandoffDisplay = "",
  [ValidateSet("auto", "chrome", "msedge", "brave", "chromium")]
  [string]$ExpectedBrowser = "auto",
  [ValidateSet("auto", "tauri", "browser")]
  [string]$ExpectedMediaReceiver = "auto",
  [ValidateSet("auto", "mp4", "hls", "dash")]
  [string]$ExpectedMediaType = "auto",
  [ValidateRange(8, 120)]
  [int]$WaitSeconds = 25,
  [switch]$SkipMedia,
  [switch]$SkipPage,
  [switch]$NonInteractive,
  [switch]$RequireTauriHidden,
  [switch]$RequireTauriTrayHidden,
  [switch]$RequireNegativeCoordinates,
  [string]$InstallerPath = "",
  [switch]$RequireProvenance,
  [switch]$RequireNsisInstall,
  [switch]$UseLocalBrowserReceiverFallback,
  [switch]$ExitCleanupOnly,
  [ValidateRange(10, 300)]
  [int]$ExitWaitSeconds = 45,
  [string]$ReportPath = "",
  [switch]$ProbeMediaTimelineGate,
  [switch]$ProbeMediaContracts,
  [switch]$ProbeWindowsContracts
)

Set-StrictMode -Version 2.0
$ErrorActionPreference = "Stop"

if ($RequireTauriTrayHidden) {
  $RequireTauriHidden = $true
}
if ($RequireNsisInstall -or $UseLocalBrowserReceiverFallback) {
  $RequireProvenance = $true
}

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
$script:ResolvedMediaType = $null
$script:MediaReceiverContract = $null
$script:MediaPlaybackContract = $null
$script:MediaAudioTelemetry = $null
$script:RuntimeLinkEvidence = $null
$script:NsisInstallEvidence = $null
$script:BrowserReceiverFallback = $null
$script:BrowserReceiverLeaseToken = ""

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

function Invoke-CaatvRawJson {
  param(
    [ValidateSet("GET", "POST")]
    [string]$Method,
    [string]$Path,
    [object]$Body = $null,
    [int]$TimeoutSec = 12,
    [switch]$WithoutToken
  )
  $headers = @{ Accept = "application/json" }
  if (-not $WithoutToken -and -not [string]::IsNullOrWhiteSpace($Token)) {
    $headers["X-CAATV-Token"] = $Token
  }
  $parameters = @{
    Uri = "$BaseUrl$Path"
    Method = $Method
    Headers = $headers
    TimeoutSec = $TimeoutSec
    UseBasicParsing = $true
  }
  if ($null -ne $Body) {
    $parameters["ContentType"] = "application/json; charset=utf-8"
    $parameters["Body"] = ($Body | ConvertTo-Json -Depth 8 -Compress)
  }
  try {
    $response = Invoke-WebRequest @parameters
    return [pscustomobject][ordered]@{
      statusCode = [int]$response.StatusCode
      body = [string]$response.Content
      rejected = $false
      error = $null
    }
  } catch {
    $response = Get-ObjectValue $_.Exception "Response"
    $statusCode = 0
    $bodyText = ""
    if ($null -ne $response) {
      try {
        $statusCode = [int](Get-ObjectValue $response "StatusCode" 0)
      } catch {
        $statusCode = 0
      }
      try {
        $stream = $response.GetResponseStream()
        if ($null -ne $stream) {
          $reader = New-Object IO.StreamReader($stream)
          try {
            $bodyText = $reader.ReadToEnd()
          } finally {
            $reader.Dispose()
          }
        }
      } catch {
        $bodyText = ""
      }
    }
    return [pscustomobject][ordered]@{
      statusCode = $statusCode
      body = $bodyText
      rejected = $statusCode -ge 400 -and $statusCode -lt 500
      error = [string]$_.Exception.Message
    }
  }
}

function Invoke-NegativeAcceptance {
  Write-Step "Verify invalid-session and invalid-pairing rejection"
  $sessionProbe = Invoke-CaatvRawJson "POST" "/api/cast/control" @{
    id = "caatv-acceptance-no-session"
    action = "pause"
  } 8
  if ([bool](Get-ObjectValue $sessionProbe "rejected" $false)) {
    Add-Result "negative.no-session" "PASS" "A cast control request without a current matching session was rejected" $sessionProbe
  } else {
    Add-Result "negative.no-session" "FAIL" "A cast control request without a current matching session was not rejected with HTTP 4xx" $sessionProbe
  }

  $pairProbe = Invoke-CaatvRawJson "POST" "/api/pair" @{
    code = "caatv-intentionally-invalid-pin"
    label = "CAATV acceptance negative probe"
  } 8 -WithoutToken
  if ([bool](Get-ObjectValue $pairProbe "rejected" $false)) {
    Add-Result "negative.invalid-pin" "PASS" "An intentionally invalid pairing code was rejected" $pairProbe
  } else {
    Add-Result "negative.invalid-pin" "FAIL" "An intentionally invalid pairing code was not rejected with HTTP 4xx" $pairProbe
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
    private static extern IntPtr GetForegroundWindow();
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
    [DllImport("user32.dll")]
    private static extern bool ShowWindowAsync(IntPtr hWnd, int command);
    [DllImport("user32.dll")]
    private static extern bool MoveWindow(IntPtr hWnd, int x, int y, int width, int height, bool repaint);
    [DllImport("user32.dll")]
    private static extern bool BringWindowToTop(IntPtr hWnd);
    [DllImport("user32.dll")]
    private static extern bool SetForegroundWindow(IntPtr hWnd);
    [DllImport("user32.dll")]
    private static extern bool SetWindowPos(IntPtr hWnd, IntPtr after, int x, int y, int width, int height, uint flags);
	public static bool EnablePerMonitorV2() {
	  try { return SetThreadDpiAwarenessContext(new IntPtr(-4)) != IntPtr.Zero; } catch (EntryPointNotFoundException) { return false; }
	}

	private static int ReadDpi(IntPtr hWnd) {
	  try { return (int)GetDpiForWindow(hWnd); } catch (EntryPointNotFoundException) { return 0; }
	}

    public static long ForegroundHandle() {
      return GetForegroundWindow().ToInt64();
    }

    public static int ProcessIdForWindow(long handle) {
      uint processId;
      GetWindowThreadProcessId(new IntPtr(handle), out processId);
      return (int)processId;
    }

    public static bool PresentWindow(long handle, int x, int y, int width, int height) {
      var hWnd = new IntPtr(handle);
      ShowWindowAsync(hWnd, 9);
      var moved = MoveWindow(hWnd, x, y, width, height, true);
      ShowWindowAsync(hWnd, 3);
      var top = SetWindowPos(hWnd, new IntPtr(-1), x, y, width, height, 0x0040);
      var untop = SetWindowPos(hWnd, new IntPtr(-2), x, y, width, height, 0x0040);
      BringWindowToTop(hWnd);
      SetForegroundWindow(hWnd);
      System.Threading.Thread.Sleep(80);
      return moved && top && untop && GetForegroundWindow() == hWnd;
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

function Get-CanonicalPath {
  param([AllowNull()][object]$Path)
  $value = ([string]$Path).Trim().Trim('"')
  if ([string]::IsNullOrWhiteSpace($value)) {
    return ""
  }
  try {
    return [IO.Path]::GetFullPath($value).TrimEnd('\')
  } catch {
    return ""
  }
}

function Get-StringSha256 {
  param([AllowNull()][object]$Value)
  $text = [string]$Value
  if ([string]::IsNullOrWhiteSpace($text)) {
    return ""
  }
  $algorithm = [Security.Cryptography.SHA256]::Create()
  try {
    $bytes = [Text.Encoding]::UTF8.GetBytes($text)
    return ([BitConverter]::ToString($algorithm.ComputeHash($bytes))).Replace("-", "")
  } finally {
    $algorithm.Dispose()
  }
}

function Convert-CimCreationDateToFileTime {
  param([AllowNull()][object]$CreationDate)
  if ($null -eq $CreationDate) {
    return 0L
  }
  try {
    $date = $null
    if ($CreationDate -is [DateTime]) {
      $date = [DateTime]$CreationDate
    } else {
      $date = [Management.ManagementDateTimeConverter]::ToDateTime([string]$CreationDate)
    }
    return [long]$date.ToUniversalTime().ToFileTimeUtc()
  } catch {
    return 0L
  }
}

function Get-ProcessCreationFileTime {
  param(
    [int]$ProcessId,
    [AllowNull()][object]$CimCreationDate = $null
  )
  if ($ProcessId -gt 0) {
    $native = $null
    try {
      $native = Get-Process -Id $ProcessId -ErrorAction Stop
      return [long]$native.StartTime.ToUniversalTime().ToFileTimeUtc()
    } catch {
      $null = $_
    } finally {
      if ($null -ne $native) {
        $native.Dispose()
      }
    }
  }
  return Convert-CimCreationDateToFileTime $CimCreationDate
}

function Initialize-WindowsCommandLineParser {
  if ("CAATVAcceptance.WindowsCommandLine" -as [type]) {
    return
  }
  Add-Type -TypeDefinition @"
using System;
using System.Collections.Generic;
using System.ComponentModel;
using System.Runtime.InteropServices;
using System.Text;

namespace CAATVAcceptance {
  public static class WindowsCommandLine {
    [DllImport("shell32.dll", SetLastError = true)]
    private static extern IntPtr CommandLineToArgvW(
      [MarshalAs(UnmanagedType.LPWStr)] string commandLine,
      out int argumentCount
    );

    [DllImport("kernel32.dll")]
    private static extern IntPtr LocalFree(IntPtr memory);

    private static bool IsSeparator(char value) {
      return value == ' ' || value == '\t';
    }

    public static string[] ParseManaged(string commandLine) {
      if (String.IsNullOrWhiteSpace(commandLine)) {
        return new string[0];
      }
      List<string> arguments = new List<string>();
      int index = 0;
      while (index < commandLine.Length) {
        while (index < commandLine.Length && IsSeparator(commandLine[index])) {
          index++;
        }
        if (index >= commandLine.Length) {
          break;
        }
        StringBuilder argument = new StringBuilder();
        bool inQuotes = false;
        while (index < commandLine.Length) {
          char current = commandLine[index];
          if (!inQuotes && IsSeparator(current)) {
            break;
          }
          if (current == '\\') {
            int slashStart = index;
            while (index < commandLine.Length && commandLine[index] == '\\') {
              index++;
            }
            int slashCount = index - slashStart;
            if (index < commandLine.Length && commandLine[index] == '"') {
              argument.Append('\\', slashCount / 2);
              if ((slashCount % 2) == 1) {
                argument.Append('"');
                index++;
              } else {
                index++;
                if (inQuotes && index < commandLine.Length && commandLine[index] == '"') {
                  argument.Append('"');
                  index++;
                } else {
                  inQuotes = !inQuotes;
                }
              }
            } else {
              argument.Append('\\', slashCount);
            }
            continue;
          }
          if (current == '"') {
            index++;
            if (inQuotes && index < commandLine.Length && commandLine[index] == '"') {
              argument.Append('"');
              index++;
            } else {
              inQuotes = !inQuotes;
            }
            continue;
          }
          argument.Append(current);
          index++;
        }
        arguments.Add(argument.ToString());
        while (index < commandLine.Length && IsSeparator(commandLine[index])) {
          index++;
        }
      }
      return arguments.ToArray();
    }

    private static string[] ParseNative(string commandLine) {
      int argumentCount;
      IntPtr argumentVector = CommandLineToArgvW(commandLine, out argumentCount);
      if (argumentVector == IntPtr.Zero) {
        throw new Win32Exception(Marshal.GetLastWin32Error());
      }
      try {
        string[] arguments = new string[argumentCount];
        for (int index = 0; index < argumentCount; index++) {
          IntPtr argument = Marshal.ReadIntPtr(argumentVector, index * IntPtr.Size);
          arguments[index] = Marshal.PtrToStringUni(argument) ?? String.Empty;
        }
        return arguments;
      } finally {
        LocalFree(argumentVector);
      }
    }

    public static string[] ParseValidated(string commandLine) {
      string[] managed = ParseManaged(commandLine);
      if (Environment.OSVersion.Platform != PlatformID.Win32NT) {
        return managed;
      }
      string[] native = ParseNative(commandLine);
      if (managed.Length != native.Length) {
        throw new InvalidOperationException("Managed Windows argv parser disagrees with CommandLineToArgvW");
      }
      for (int index = 0; index < managed.Length; index++) {
        if (!StringComparer.Ordinal.Equals(managed[index], native[index])) {
          throw new InvalidOperationException("Managed Windows argv parser disagrees with CommandLineToArgvW");
        }
      }
      return managed;
    }
  }
}
"@
}

function Test-ExactUserDataDirArgument {
  param(
    [AllowNull()][object]$CommandLine,
    [AllowNull()][object]$ProfilePath
  )
  $command = [string]$CommandLine
  $canonicalProfile = Get-CanonicalPath $ProfilePath
  if ([string]::IsNullOrWhiteSpace($command) -or [string]::IsNullOrWhiteSpace($canonicalProfile)) {
    return $false
  }
  Initialize-WindowsCommandLineParser
  try {
    $arguments = @([CAATVAcceptance.WindowsCommandLine]::ParseValidated($command))
  } catch {
    return $false
  }
  $matchCount = 0
  $matchedValue = ""
  $prefix = "--user-data-dir="
  for ($index = 1; $index -lt $arguments.Count; $index++) {
    $argument = [string]$arguments[$index]
    if ($argument.Equals("--", [StringComparison]::Ordinal)) {
      break
    }
    if ($argument.Equals("--user-data-dir", [StringComparison]::Ordinal)) {
      $matchCount++
      $matchedValue = ""
      continue
    }
    if ($argument.StartsWith($prefix, [StringComparison]::Ordinal)) {
      $matchCount++
      $matchedValue = $argument.Substring($prefix.Length)
    }
  }
  return ($matchCount -eq 1) -and $matchedValue.Equals($canonicalProfile, [StringComparison]::OrdinalIgnoreCase)
}

function Get-InstalledBrowserByExecutablePath {
  param([AllowNull()][object]$ExecutablePath)
  $actualPath = Get-CanonicalPath $ExecutablePath
  if ([string]::IsNullOrWhiteSpace($actualPath)) {
    return @()
  }
  return @($script:InstalledBrowsers | Where-Object {
    $candidatePath = Get-CanonicalPath (Get-ObjectValue $_ "path" "")
    -not [string]::IsNullOrWhiteSpace($candidatePath) -and
    $candidatePath.Equals($actualPath, [StringComparison]::OrdinalIgnoreCase)
  })
}

function Convert-CimBrowserProcessEvidence {
  param(
    [object]$Process,
    [string]$ProfilePath
  )
  $executablePath = Get-CanonicalPath (Get-ObjectValue $Process "ExecutablePath" "")
  $installedMatches = @(Get-InstalledBrowserByExecutablePath $executablePath)
  $processID = [int](Get-ObjectValue $Process "ProcessId" 0)
  return [pscustomobject][ordered]@{
    processId = $processID
    parentProcessId = [int](Get-ObjectValue $Process "ParentProcessId" 0)
    processCreationFileTime = Get-ProcessCreationFileTime $processID (Get-ObjectValue $Process "CreationDate")
    name = [string](Get-ObjectValue $Process "Name" "")
    browser = if ($installedMatches.Count -eq 1) { [string](Get-ObjectValue $installedMatches[0] "name" "") } else { "" }
    executablePath = $executablePath
    commandLine = [string](Get-ObjectValue $Process "CommandLine" "")
    profilePath = Get-CanonicalPath $ProfilePath
    installedBrowserMatchCount = $installedMatches.Count
  }
}

function Test-ExactProfileProcessIdentity {
  param(
    [object]$Process,
    [object]$Expected,
    [string]$ProfilePath
  )
  $actual = Convert-CimBrowserProcessEvidence $Process $ProfilePath
  $expectedProcessID = [int](Get-ObjectValue $Expected "processId" 0)
  $expectedCreation = [long](Get-ObjectValue $Expected "processCreationFileTime" 0)
  $expectedPath = Get-CanonicalPath (Get-ObjectValue $Expected "executablePath" "")
  $expectedBrowser = [string](Get-ObjectValue $Expected "browser" "")
  $commandMatches = Test-ExactUserDataDirArgument (Get-ObjectValue $Process "CommandLine" "") $ProfilePath
  $pathMatches = (
    -not [string]::IsNullOrWhiteSpace($expectedPath) -and
    ([string](Get-ObjectValue $actual "executablePath" "")).Equals($expectedPath, [StringComparison]::OrdinalIgnoreCase)
  )
  $browserMatches = (
    -not [string]::IsNullOrWhiteSpace($expectedBrowser) -and
    [string](Get-ObjectValue $actual "browser" "") -eq $expectedBrowser -and
    [int](Get-ObjectValue $actual "installedBrowserMatchCount" 0) -eq 1
  )
  $creationMatches = $expectedCreation -gt 0 -and [long](Get-ObjectValue $actual "processCreationFileTime" 0) -eq $expectedCreation
  $pass = $expectedProcessID -gt 0 -and [int](Get-ObjectValue $actual "processId" 0) -eq $expectedProcessID -and $creationMatches -and $pathMatches -and $browserMatches -and $commandMatches
  return [pscustomobject][ordered]@{
    pass = $pass
    expected = $Expected
    actual = $actual
    commandMatches = $commandMatches
    pathMatches = $pathMatches
    browserMatches = $browserMatches
    creationMatches = $creationMatches
  }
}

function Stop-ExactProfileProcess {
  param(
    [object]$Expected,
    [string]$ProfileLeaf
  )
  $processID = [int](Get-ObjectValue $Expected "processId" 0)
  $profilePath = Get-CanonicalPath (Join-Path ([IO.Path]::GetTempPath()) $ProfileLeaf)
  if ($processID -le 0) {
    return [pscustomobject][ordered]@{ pass = $false; killed = $false; alreadyGone = $false; reasonCode = "invalid-process-id"; expected = $Expected }
  }
  $fresh = $null
  try {
    $fresh = @(Get-CimInstance Win32_Process -Filter ("ProcessId = {0}" -f $processID) -ErrorAction Stop | Select-Object -First 1)[0]
  } catch {
    return [pscustomobject][ordered]@{ pass = $false; killed = $false; alreadyGone = $false; reasonCode = "identity-query-failed"; expected = $Expected; error = [string]$_.Exception.Message }
  }
  if ($null -eq $fresh) {
    return [pscustomobject][ordered]@{ pass = $true; killed = $false; alreadyGone = $true; reasonCode = "already-gone"; expected = $Expected }
  }
  $firstIdentity = Test-ExactProfileProcessIdentity $fresh $Expected $profilePath
  if (-not [bool](Get-ObjectValue $firstIdentity "pass" $false)) {
    return [pscustomobject][ordered]@{ pass = $false; killed = $false; alreadyGone = $false; reasonCode = "identity-mismatch"; identity = $firstIdentity }
  }
  $native = $null
  try {
    $native = Get-Process -Id $processID -ErrorAction Stop
    $nativePath = Get-CanonicalPath (Get-ObjectValue $native "Path" "")
    $nativeCreation = [long]$native.StartTime.ToUniversalTime().ToFileTimeUtc()
    $expectedPath = Get-CanonicalPath (Get-ObjectValue $Expected "executablePath" "")
    $expectedCreation = [long](Get-ObjectValue $Expected "processCreationFileTime" 0)
    if (-not $nativePath.Equals($expectedPath, [StringComparison]::OrdinalIgnoreCase) -or $nativeCreation -ne $expectedCreation) {
      return [pscustomobject][ordered]@{ pass = $false; killed = $false; alreadyGone = $false; reasonCode = "native-identity-mismatch"; identity = $firstIdentity; nativePath = $nativePath; nativeCreationFileTime = $nativeCreation }
    }
    $nativeHandle = $native.Handle
    if ($nativeHandle -eq [IntPtr]::Zero) {
      throw "Could not acquire a stable process handle"
    }
    $freshAgain = @(Get-CimInstance Win32_Process -Filter ("ProcessId = {0}" -f $processID) -ErrorAction Stop | Select-Object -First 1)[0]
    if ($null -eq $freshAgain) {
      return [pscustomobject][ordered]@{ pass = $true; killed = $false; alreadyGone = $true; reasonCode = "gone-before-kill"; identity = $firstIdentity }
    }
    $secondIdentity = Test-ExactProfileProcessIdentity $freshAgain $Expected $profilePath
    if (-not [bool](Get-ObjectValue $secondIdentity "pass" $false)) {
      return [pscustomobject][ordered]@{ pass = $false; killed = $false; alreadyGone = $false; reasonCode = "identity-changed-before-kill"; identity = $secondIdentity }
    }
    $native.Kill()
    [void]$native.WaitForExit(5000)
    return [pscustomobject][ordered]@{ pass = $true; killed = $true; alreadyGone = $false; reasonCode = "killed-exact-handle"; identity = $secondIdentity }
  } catch {
    return [pscustomobject][ordered]@{ pass = $false; killed = $false; alreadyGone = $false; reasonCode = "handle-kill-failed"; identity = $firstIdentity; error = [string]$_.Exception.Message }
  } finally {
    if ($null -ne $native) {
      $native.Dispose()
    }
  }
}

function Clear-ExactProfileProcesses {
  param([string]$ProfileLeaf)
  $profilePath = Get-CanonicalPath (Join-Path ([IO.Path]::GetTempPath()) $ProfileLeaf)
  $initial = Get-CimProcessesByProfile $ProfileLeaf
  $identities = @((Get-ObjectValue $initial "processes" @()))
  $results = @()
  if ([bool](Get-ObjectValue $initial "querySucceeded" $false)) {
    foreach ($identity in $identities) {
      $results += Stop-ExactProfileProcess $identity $ProfileLeaf
    }
  }
  $remaining = Wait-ProfileProcessesGone $ProfileLeaf 10
  $failed = @($results | Where-Object { -not [bool](Get-ObjectValue $_ "pass" $false) })
  $pass = (
    [bool](Get-ObjectValue $initial "querySucceeded" $false) -and
    $failed.Count -eq 0 -and
    [bool](Get-ObjectValue $remaining "querySucceeded" $false) -and
    @((Get-ObjectValue $remaining "processes" @())).Count -eq 0
  )
  return [pscustomobject][ordered]@{
    profilePath = $profilePath
    pass = $pass
    identityCount = $identities.Count
    results = $results
    initial = $initial
    remaining = $remaining
  }
}

function Get-CimProcessesByProfile {
  param([string]$ProfileLeaf)
  $profilePath = Get-CanonicalPath (Join-Path ([IO.Path]::GetTempPath()) $ProfileLeaf)
  try {
    $processes = @(
      Get-CimInstance Win32_Process -ErrorAction Stop |
        Where-Object {
          $_.Name -match "^(chrome|msedge|brave|chromium)\.exe$" -and
          (Test-ExactUserDataDirArgument $_.CommandLine $profilePath)
        } |
        ForEach-Object { Convert-CimBrowserProcessEvidence $_ $profilePath }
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

function Get-ForegroundWindowEvidence {
  $handle = [long][CAATVAcceptance.NativeWindows]::ForegroundHandle()
  $processID = 0
  if ($handle -ne 0) {
    $processID = [int][CAATVAcceptance.NativeWindows]::ProcessIdForWindow($handle)
  }
  return [pscustomobject][ordered]@{
    handle = $handle
    processId = $processID
    capturedAt = (Get-Date).ToString("o")
  }
}

function Get-ProcessWindows {
  param(
    [object[]]$Processes,
    [string]$Kind,
    [object]$Foreground = $null
  )
  if ($null -eq $Foreground) {
    $Foreground = Get-ForegroundWindowEvidence
  }
  $foregroundHandle = [long](Get-ObjectValue $Foreground "handle" 0)
  $foregroundProcessID = [int](Get-ObjectValue $Foreground "processId" 0)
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
        processCreationFileTime = [long](Get-ObjectValue $process "processCreationFileTime" 0)
        browser = $name
        executablePath = Get-CanonicalPath (Get-ObjectValue $process "executablePath" "")
        profilePath = Get-CanonicalPath (Get-ObjectValue $process "profilePath" "")
        commandLine = [string](Get-ObjectValue $process "commandLine" "")
        handle = $window.Handle
        isForeground = [long]$window.Handle -eq $foregroundHandle -and $pidValue -eq $foregroundProcessID
        foregroundHandle = $foregroundHandle
        foregroundProcessId = $foregroundProcessID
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
        rect = [pscustomobject][ordered]@{
          x = $window.Left
          y = $window.Top
          width = $width
          height = $height
        }
      }
    }
  }
  return @($windows)
}

function Get-BrowserNameForProcess {
  param([object]$Process)
  $name = ([string](Get-ObjectValue $Process "Name" "unknown.exe")).ToLowerInvariant().Replace(".exe", "")
  $pathMatches = @(Get-InstalledBrowserByExecutablePath (Get-ObjectValue $Process "ExecutablePath" ""))
  if ($pathMatches.Count -eq 1) {
    return [string](Get-ObjectValue $pathMatches[0] "name" $name)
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
  $foreground = Get-ForegroundWindowEvidence
  if ([bool](Get-ObjectValue $query "querySucceeded" $false)) {
    $windows = @(Get-ProcessWindows $processes $kind $foreground)
  }
  return [pscustomobject][ordered]@{
    querySucceeded = [bool](Get-ObjectValue $query "querySucceeded" $false)
    processes = $processes
    windows = $windows
    foreground = $foreground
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
	pass = [bool](Get-ObjectValue $Window "visible" $false) -and -not [bool](Get-ObjectValue $Window "minimized" $false) -and [bool](Get-ObjectValue $Window "isForeground" $false) -and $centerInside -and $coverage -ge 0.80 -and $displayCoverage -ge 0.90
    foreground = [bool](Get-ObjectValue $Window "isForeground" $false)
    foregroundHandle = [long](Get-ObjectValue $Window "foregroundHandle" 0)
    foregroundProcessId = [int](Get-ObjectValue $Window "foregroundProcessId" 0)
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
        foreground = Get-ObjectValue $lastQuery "foreground"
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
        foreground = Get-ObjectValue $lastQuery "foreground"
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
            foreground = Get-ObjectValue $lastQuery "foreground"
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
            foreground = Get-ObjectValue $lastQuery "foreground"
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
    foreground = Get-ObjectValue $lastQuery "foreground"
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
  param(
    [string]$ProfileLeaf,
    [int]$TimeoutSeconds = 8
  )
  $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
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

function Test-LocalBrowserReceiverFallbackContract {
  param(
    [string]$URL,
    [string]$ExpectedReceiver,
    [string]$Browser,
    [bool]$RequireTauri,
    [bool]$MediaSkipped
  )
  $uri = $null
  $local = $false
  try {
    $uri = New-Object Uri($URL)
    $local = $uri.IsAbsoluteUri -and $uri.IsLoopback
  } catch {
    $local = $false
  }
  $receiverValid = $ExpectedReceiver.Trim().ToLowerInvariant() -eq "browser"
  $browserValid = @("chrome", "msedge") -contains $Browser.Trim().ToLowerInvariant()
  $pass = $local -and $receiverValid -and $browserValid -and -not $RequireTauri -and -not $MediaSkipped
  $reasonCode = if (-not $local) {
    "base-url-not-loopback"
  } elseif (-not $receiverValid) {
    "browser-receiver-not-required"
  } elseif (-not $browserValid) {
    "browser-selection-not-chrome-or-edge"
  } elseif ($RequireTauri) {
    "tauri-receiver-conflict"
  } elseif ($MediaSkipped) {
    "media-skipped"
  } else {
    "ready"
  }
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    baseUrl = $URL
    loopback = $local
    expectedReceiver = $ExpectedReceiver.Trim().ToLowerInvariant()
    expectedBrowser = $Browser.Trim().ToLowerInvariant()
    requireTauriHidden = $RequireTauri
    skipMedia = $MediaSkipped
  }
}

function Get-DesktopShellRuntimeIdentity {
  param(
    [int]$ProcessId,
    [string]$ExpectedPath,
    [string]$ExpectedSha256,
    [long]$ExpectedStartTimeUtcTicks = 0,
    [bool]$RequireResponding = $false
  )
  $process = $null
  $actualPath = ""
  $actualSha256 = ""
  $startTimeUtcTicks = 0L
  $responding = $false
  $processName = ""
  $errors = @()
  try {
    $process = Get-Process -Id $ProcessId -ErrorAction Stop
    $processName = [string](Get-ObjectValue $process "ProcessName" "")
    $actualPath = [string](Get-ObjectValue $process "Path" "")
    $startTimeUtcTicks = [long]$process.StartTime.ToUniversalTime().Ticks
    $responding = [bool](Get-ObjectValue $process "Responding" $false)
  } catch {
    $errors += [string]$_.Exception.Message
  }
  if (-not [string]::IsNullOrWhiteSpace($actualPath)) {
    try {
      $actualPath = [IO.Path]::GetFullPath($actualPath)
      $actualSha256 = [string](Get-ObjectValue (Get-FileHash -LiteralPath $actualPath -Algorithm SHA256 -ErrorAction Stop) "Hash" "")
    } catch {
      $errors += [string]$_.Exception.Message
    }
  }
  $normalizedExpectedPath = ""
  try {
    $normalizedExpectedPath = [IO.Path]::GetFullPath($ExpectedPath)
  } catch {
    $errors += [string]$_.Exception.Message
  }
  $pathMatches = (
    -not [string]::IsNullOrWhiteSpace($normalizedExpectedPath) -and
    -not [string]::IsNullOrWhiteSpace($actualPath) -and
    $actualPath.Equals($normalizedExpectedPath, [StringComparison]::OrdinalIgnoreCase)
  )
  $hashMatches = (
    -not [string]::IsNullOrWhiteSpace($ExpectedSha256) -and
    -not [string]::IsNullOrWhiteSpace($actualSha256) -and
    $actualSha256.Equals($ExpectedSha256, [StringComparison]::OrdinalIgnoreCase)
  )
  $startTimeMatches = $ExpectedStartTimeUtcTicks -le 0 -or $startTimeUtcTicks -eq $ExpectedStartTimeUtcTicks
  $nameMatches = $processName.Equals("caatv-desktop-shell", [StringComparison]::OrdinalIgnoreCase)
  $pass = (
    $null -ne $process -and
    $ProcessId -gt 0 -and
    $nameMatches -and
    $startTimeUtcTicks -gt 0 -and
    $startTimeMatches -and
    $pathMatches -and
    $hashMatches -and
    $errors.Count -eq 0 -and
    (-not $RequireResponding -or $responding)
  )
  $reasonCode = if ($null -eq $process) {
    "process-missing"
  } elseif (-not $nameMatches) {
    "process-name-mismatch"
  } elseif (-not $startTimeMatches) {
    "process-creation-mismatch"
  } elseif (-not $pathMatches) {
    "process-path-mismatch"
  } elseif (-not $hashMatches) {
    "process-hash-mismatch"
  } elseif ($RequireResponding -and -not $responding) {
    "process-not-responding"
  } elseif ($errors.Count -gt 0) {
    "identity-query-failed"
  } else {
    "ready"
  }
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    processId = $ProcessId
    processName = $processName
    startTimeUtcTicks = $startTimeUtcTicks
    expectedStartTimeUtcTicks = $ExpectedStartTimeUtcTicks
    executablePath = $actualPath
    expectedExecutablePath = $normalizedExpectedPath
    sha256 = $actualSha256
    expectedSha256 = $ExpectedSha256
    pathMatches = $pathMatches
    hashMatches = $hashMatches
    startTimeMatches = $startTimeMatches
    responding = $responding
    requireResponding = $RequireResponding
    errors = $errors
  }
}

function Enter-LocalBrowserReceiverFallback {
  $contract = Test-LocalBrowserReceiverFallbackContract `
    $BaseUrl `
    $ExpectedMediaReceiver `
    $ExpectedBrowser `
    ([bool]$RequireTauriHidden) `
    ([bool]$SkipMedia)
  $script:BrowserReceiverFallback = [pscustomobject][ordered]@{
    requested = $true
    contract = $contract
    selectedBrowser = $ExpectedBrowser
    selectedBrowserPath = ""
    launchedProcessId = 0
    selectedWindow = $null
    mediaCleanup = $null
    pageSelectedBrowserPath = ""
    pageLaunchedProcessId = 0
    pageSelectedWindow = $null
    pageRebindStatus = $null
    pageInputBinding = $null
    pageCleanup = $null
    receiverLease = [pscustomobject][ordered]@{
      acquired = $false
      released = $false
      acquire = $null
      release = $null
      error = ""
    }
  }
  if (-not [bool](Get-ObjectValue $contract "pass" $false)) {
    Add-Result "media.browser-fallback.precondition" "FAIL" "The local-only browser receiver fallback contract is invalid" $script:BrowserReceiverFallback
    throw "Local browser receiver fallback precondition failed: $(Get-ObjectValue $contract 'reasonCode' '')"
  }
  $runtimeContract = Get-ObjectValue $script:RuntimeLinkEvidence "contract"
  if (-not [bool](Get-ObjectValue $script:RuntimeLinkEvidence "pass" $false) -or -not [bool](Get-ObjectValue $runtimeContract "pass" $false)) {
    Add-Result "media.browser-fallback.precondition" "FAIL" "The browser receiver fallback requires exact BaseUrl sidecar and desktop-shell provenance" $script:RuntimeLinkEvidence
    throw "Local browser receiver fallback requires strict runtime provenance"
  }
  Add-Result "media.browser-fallback.precondition" "PASS" "The local-only browser receiver lease precondition and runtime provenance are complete" $script:BrowserReceiverFallback
  try {
    $acquire = Invoke-CaatvJson "POST" "/api/cast/acceptance/receiver" @{ action = "acquire"; receiverKind = "browser"; ttlSeconds = 900 } 8
    $leaseToken = [string](Get-ObjectValue $acquire "token" "")
    $receiverKind = ([string](Get-ObjectValue $acquire "receiverKind" "")).ToLowerInvariant()
    $expiresAtText = [string](Get-ObjectValue $acquire "expiresAt" "")
    $expiresAt = [DateTime]::MinValue
    if (-not [DateTime]::TryParse($expiresAtText, [Globalization.CultureInfo]::InvariantCulture, [Globalization.DateTimeStyles]::RoundtripKind, [ref]$expiresAt)) {
      throw "Receiver lease response has an invalid expiresAt value"
    }
    if ([string]::IsNullOrWhiteSpace($leaseToken) -or $receiverKind -ne "browser" -or $expiresAt.ToUniversalTime() -le (Get-Date).ToUniversalTime()) {
      throw "Receiver lease acquire response is incomplete"
    }
    $script:BrowserReceiverLeaseToken = $leaseToken
    $script:BrowserReceiverFallback.receiverLease.acquired = $true
    $script:BrowserReceiverFallback.receiverLease.acquire = [pscustomobject][ordered]@{
      receiverKind = $receiverKind
      expiresAt = $expiresAt.ToUniversalTime().ToString("o")
      tokenPresent = $true
      tokenSha256 = Get-StringSha256 $leaseToken
    }
    Add-Result "media.browser-fallback.lease-acquire" "PASS" "A local acceptance receiver lease reserved the browser receiver without suspending the desktop shell" $script:BrowserReceiverFallback
  } catch {
    $script:BrowserReceiverFallback.receiverLease.error = [string]$_.Exception.Message
    Add-Result "media.browser-fallback.lease-acquire" "FAIL" "The local acceptance browser receiver lease could not be acquired" $script:BrowserReceiverFallback
    throw
  }
}

function Select-LocalBrowserReceiver {
  param([string]$CastId)
  $browserMatches = @($script:InstalledBrowsers | Where-Object { [string](Get-ObjectValue $_ "name" "") -eq $ExpectedBrowser })
  if ($browserMatches.Count -ne 1) {
    Add-Result "media.browser-fallback.launch" "FAIL" "The requested browser selection is missing or ambiguous" @{ expectedBrowser = $ExpectedBrowser; matches = $browserMatches }
    throw "Expected browser $ExpectedBrowser is missing or ambiguous"
  }
  $browserPath = Get-CanonicalPath (Get-ObjectValue $browserMatches[0] "path" "")
  $cleanup = Clear-ExactProfileProcesses "caatv-cast-receiver"
  $script:BrowserReceiverFallback.mediaCleanup = $cleanup
  if (-not [bool](Get-ObjectValue $cleanup "pass" $false)) {
    Add-Result "media.browser-fallback.launch" "FAIL" "The dedicated receiver profile could not be cleared with exact process identities before browser selection" $script:BrowserReceiverFallback
    throw "Dedicated receiver cleanup failed before exact browser selection"
  }

  $display = $script:SelectedStartDisplay
  $displayID = [Uri]::EscapeDataString([string](Get-ObjectValue $display "id" ""))
  $receiverURL = "$BaseUrl/cast?caatvCast=$([Uri]::EscapeDataString($CastId))&caatvPresentationSeq=$([int](Get-ObjectValue (Invoke-CaatvJson 'GET' '/api/cast/status' $null 5) 'presentationSeq' 0))&caatvDisplay=$displayID"
  $profileDir = Join-Path ([IO.Path]::GetTempPath()) "caatv-cast-receiver"
  $arguments = @(
    "--app=$receiverURL",
    "--autoplay-policy=no-user-gesture-required",
    "--user-data-dir=`"$profileDir`"",
    "--start-fullscreen",
    "--no-first-run",
    "--no-default-browser-check",
    "--disable-session-crashed-bubble",
    "--window-position=$([int](Get-ObjectValue $display 'x' 0)),$([int](Get-ObjectValue $display 'y' 0))",
    "--window-size=$([int](Get-ObjectValue $display 'width' 0)),$([int](Get-ObjectValue $display 'height' 0))"
  )
  $launched = Start-Process -FilePath $browserPath -ArgumentList $arguments -PassThru -ErrorAction Stop
  $script:BrowserReceiverFallback.selectedBrowserPath = $browserPath
  $script:BrowserReceiverFallback.launchedProcessId = [int]$launched.Id

  $deadline = (Get-Date).AddSeconds([Math]::Min($WaitSeconds, 20))
  $selectedWindow = $null
  $lastQuery = $null
  do {
    $lastQuery = Get-CastWindows "media" "browser"
    $windowMatches = @((Get-ObjectValue $lastQuery "windows" @()) | Where-Object {
      [string](Get-ObjectValue $_ "browser" "") -eq $ExpectedBrowser -and
      [string]::Equals((Get-CanonicalPath (Get-ObjectValue $_ "executablePath" "")), $browserPath, [StringComparison]::OrdinalIgnoreCase) -and
      [long](Get-ObjectValue $_ "processCreationFileTime" 0) -gt 0 -and
      [bool](Get-ObjectValue $_ "visible" $false)
    })
    if ($windowMatches.Count -gt 0) {
      $selectedWindow = Get-LargestWindow $windowMatches
      $handle = [long](Get-ObjectValue $selectedWindow "handle" 0)
      if ($handle -ne 0) {
        [CAATVAcceptance.NativeWindows]::PresentWindow(
          $handle,
          [int](Get-ObjectValue $display "x" 0),
          [int](Get-ObjectValue $display "y" 0),
          [int](Get-ObjectValue $display "width" 0),
          [int](Get-ObjectValue $display "height" 0)
        ) | Out-Null
        $lastQuery = Get-CastWindows "media" "browser"
        $selectedWindow = Get-LargestWindow @((Get-ObjectValue $lastQuery "windows" @()) | Where-Object {
          [string](Get-ObjectValue $_ "browser" "") -eq $ExpectedBrowser -and
          [string]::Equals((Get-CanonicalPath (Get-ObjectValue $_ "executablePath" "")), $browserPath, [StringComparison]::OrdinalIgnoreCase) -and
          [long](Get-ObjectValue $_ "processCreationFileTime" 0) -gt 0
        })
        $assessment = Test-WindowOnDisplay $selectedWindow $display
        if ([bool](Get-ObjectValue $assessment "pass" $false)) {
          break
        }
      }
    }
    $selectedWindow = $null
    Start-Sleep -Milliseconds 300
  } while ((Get-Date) -lt $deadline)
  if ($null -eq $selectedWindow) {
    Add-Result "media.browser-fallback.launch" "FAIL" "The selected browser receiver did not become the foreground target window" @{ expectedBrowser = $ExpectedBrowser; browserPath = $browserPath; receiverURL = $receiverURL; query = $lastQuery }
    throw "Selected browser receiver did not become the foreground target window"
  }
  $script:BrowserReceiverFallback.selectedWindow = $selectedWindow
  Add-Result "media.browser-fallback.launch" "PASS" "The exact local browser receiver process and foreground window were selected by path, profile, PID, and creation time" $script:BrowserReceiverFallback
}

function Select-LocalBrowserPage {
  param([string]$CastId)
  $browserMatches = @($script:InstalledBrowsers | Where-Object { [string](Get-ObjectValue $_ "name" "") -eq $ExpectedBrowser })
  $precondition = [pscustomobject][ordered]@{
    requested = [bool]$UseLocalBrowserReceiverFallback
    baseUrl = $BaseUrl
    loopback = $false
    expectedBrowser = $ExpectedBrowser
    browserMatches = $browserMatches
  }
  try {
    $baseURI = New-Object Uri($BaseUrl)
    $precondition.loopback = $baseURI.IsAbsoluteUri -and $baseURI.IsLoopback
  } catch {
    $precondition.loopback = $false
  }
  if (-not $precondition.loopback -or $browserMatches.Count -ne 1 -or -not (@("chrome", "msedge") -contains $ExpectedBrowser)) {
    Add-Result "page.browser-fallback.precondition" "FAIL" "The local page browser selection precondition is incomplete or ambiguous" $precondition
    throw "Exact local page browser selection precondition failed"
  }
  Add-Result "page.browser-fallback.precondition" "PASS" "The exact Chrome or Edge page browser is installed uniquely and BaseUrl is loopback-only" $precondition

  $browserPath = Get-CanonicalPath (Get-ObjectValue $browserMatches[0] "path" "")
  $cleanup = Clear-ExactProfileProcesses "caatv-cast-page"
  $script:BrowserReceiverFallback.pageCleanup = $cleanup
  if (-not [bool](Get-ObjectValue $cleanup "pass" $false)) {
    Add-Result "page.browser-fallback.launch" "FAIL" "The dedicated page profile could not be cleared with exact process identities before browser selection" $script:BrowserReceiverFallback
    throw "Dedicated page cleanup failed before exact browser selection"
  }

  $display = $script:SelectedStartDisplay
  $profileDir = Join-Path ([IO.Path]::GetTempPath()) "caatv-cast-page"
  $arguments = @(
    "--app=$PageUrl",
    "--new-window",
    "--user-data-dir=`"$profileDir`"",
    "--start-fullscreen",
    "--no-first-run",
    "--no-default-browser-check",
    "--disable-session-crashed-bubble",
    "--window-position=$([int](Get-ObjectValue $display 'x' 0)),$([int](Get-ObjectValue $display 'y' 0))",
    "--window-size=$([int](Get-ObjectValue $display 'width' 0)),$([int](Get-ObjectValue $display 'height' 0))"
  )
  $launched = Start-Process -FilePath $browserPath -ArgumentList $arguments -PassThru -ErrorAction Stop
  $script:BrowserReceiverFallback.pageSelectedBrowserPath = $browserPath
  $script:BrowserReceiverFallback.pageLaunchedProcessId = [int]$launched.Id

  $deadline = (Get-Date).AddSeconds([Math]::Min($WaitSeconds, 20))
  $selectedWindow = $null
  $lastQuery = $null
  $rebindStatus = $null
  do {
    $lastQuery = Get-CastWindows "page" "browser"
    $windowMatches = @((Get-ObjectValue $lastQuery "windows" @()) | Where-Object {
      [string](Get-ObjectValue $_ "browser" "") -eq $ExpectedBrowser -and
      [string]::Equals((Get-CanonicalPath (Get-ObjectValue $_ "executablePath" "")), $browserPath, [StringComparison]::OrdinalIgnoreCase) -and
      [long](Get-ObjectValue $_ "processCreationFileTime" 0) -gt 0 -and
      [bool](Get-ObjectValue $_ "visible" $false)
    })
    if ($windowMatches.Count -gt 0) {
      if ($null -eq $rebindStatus) {
        try {
          $rebindStatus = Invoke-CaatvJson "POST" "/api/cast/control" @{
            id = $CastId
            action = "rebind_page"
          } 15
          if (-not (Test-ActiveCastIdentity $rebindStatus $CastId)) {
            throw "Page browser rebind response belongs to another cast"
          }
          if ([string](Get-ObjectValue $rebindStatus "command" "") -ne "rebind_page") {
            throw "Page browser rebind response did not acknowledge rebind_page"
          }
          $pageInputBinding = Get-ObjectValue $rebindStatus "pageInputBinding"
          if ($null -eq $pageInputBinding) {
            throw "Page browser rebind response omitted pageInputBinding"
          }
          $script:BrowserReceiverFallback.pageRebindStatus = $rebindStatus
          $script:BrowserReceiverFallback.pageInputBinding = $pageInputBinding
        } catch {
          Add-Result "page.browser-fallback.launch" "FAIL" "The selected page browser opened, but the backend could not rebind its PID, creation time, foreground HWND, and display" @{ expectedBrowser = $ExpectedBrowser; browserPath = $browserPath; query = $lastQuery; error = [string]$_.Exception.Message }
          throw
        }
      }
      $lastQuery = Get-CastWindows "page" "browser"
      $selectedWindow = Get-LargestWindow @((Get-ObjectValue $lastQuery "windows" @()) | Where-Object {
        [string](Get-ObjectValue $_ "browser" "") -eq $ExpectedBrowser -and
        [string]::Equals((Get-CanonicalPath (Get-ObjectValue $_ "executablePath" "")), $browserPath, [StringComparison]::OrdinalIgnoreCase) -and
        [long](Get-ObjectValue $_ "processCreationFileTime" 0) -gt 0
      })
      $assessment = Test-WindowOnDisplay $selectedWindow $display
      $binding = Get-ObjectValue $script:BrowserReceiverFallback "pageInputBinding"
      $bindingMatches = (
        $null -ne $binding -and
        [string](Get-ObjectValue $binding "castId" "") -eq $CastId -and
        [int](Get-ObjectValue $binding "presentationSeq" 0) -gt 0 -and
        [int](Get-ObjectValue $binding "presentationSeq" 0) -eq [int](Get-ObjectValue $rebindStatus "presentationSeq" 0) -and
        [string]::Equals((Get-CanonicalPath (Get-ObjectValue $binding "profilePath" "")), (Get-CanonicalPath $profileDir), [StringComparison]::OrdinalIgnoreCase) -and
        [string]::Equals((Get-CanonicalPath (Get-ObjectValue $binding "executablePath" "")), $browserPath, [StringComparison]::OrdinalIgnoreCase) -and
        [int](Get-ObjectValue $binding "processId" 0) -eq [int](Get-ObjectValue $selectedWindow "processId" 0) -and
        [long](Get-ObjectValue $binding "processCreatedFileTime" 0) -eq [long](Get-ObjectValue $selectedWindow "processCreationFileTime" 0) -and
        [long](Get-ObjectValue $binding "windowHandle" 0) -eq [long](Get-ObjectValue $selectedWindow "handle" 0) -and
        [int](Get-ObjectValue $binding "windowX" 0) -eq [int](Get-ObjectValue $selectedWindow "left" 0) -and
        [int](Get-ObjectValue $binding "windowY" 0) -eq [int](Get-ObjectValue $selectedWindow "top" 0) -and
        [int](Get-ObjectValue $binding "windowWidth" 0) -eq [int](Get-ObjectValue $selectedWindow "width" 0) -and
        [int](Get-ObjectValue $binding "windowHeight" 0) -eq [int](Get-ObjectValue $selectedWindow "height" 0) -and
        [string](Get-ObjectValue $binding "displayId" "") -eq [string](Get-ObjectValue $display "id" "") -and
        [int](Get-ObjectValue $binding "displayX" 0) -eq [int](Get-ObjectValue $display "x" 0) -and
        [int](Get-ObjectValue $binding "displayY" 0) -eq [int](Get-ObjectValue $display "y" 0) -and
        [int](Get-ObjectValue $binding "displayWidth" 0) -eq [int](Get-ObjectValue $display "width" 0) -and
        [int](Get-ObjectValue $binding "displayHeight" 0) -eq [int](Get-ObjectValue $display "height" 0) -and
        -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $binding "boundAt" ""))
      )
      if ([bool](Get-ObjectValue $assessment "pass" $false) -and $bindingMatches) {
        break
      }
    }
    $selectedWindow = $null
    Start-Sleep -Milliseconds 300
  } while ((Get-Date) -lt $deadline)
  if ($null -eq $selectedWindow) {
    Add-Result "page.browser-fallback.launch" "FAIL" "The exact selected page browser did not become the backend-bound foreground target window" @{ expectedBrowser = $ExpectedBrowser; browserPath = $browserPath; pageURL = $PageUrl; rebindStatus = $rebindStatus; query = $lastQuery }
    throw "Selected page browser did not become the backend-bound foreground target window"
  }
  $script:BrowserReceiverFallback.pageSelectedWindow = $selectedWindow
  Add-Result "page.browser-fallback.launch" "PASS" "The exact page browser foreground window matches the backend input binding by cast, presentation, profile, executable, PID, creation time, HWND, rectangle, and display" $script:BrowserReceiverFallback
}

function Exit-LocalBrowserReceiverFallback {
  param(
    [switch]$SuppressMissing,
    [string]$ResultId = "media.browser-fallback.lease-release"
  )
  $lease = Get-ObjectValue $script:BrowserReceiverFallback "receiverLease"
  $alreadyReleased = $null -ne $lease -and [bool](Get-ObjectValue $lease "released" $false)
  if ([string]::IsNullOrWhiteSpace($script:BrowserReceiverLeaseToken)) {
    if (-not $SuppressMissing -and $UseLocalBrowserReceiverFallback -and -not $alreadyReleased) {
      Add-Result $ResultId "FAIL" "No acquired browser receiver lease token was available to release" $script:BrowserReceiverFallback
    }
    return
  }
  $token = $script:BrowserReceiverLeaseToken
  try {
    $release = Invoke-CaatvJson "POST" "/api/cast/acceptance/receiver" @{ action = "release"; token = $token } 8
    $released = [bool](Get-ObjectValue $release "released" $false)
    $receiverKind = ([string](Get-ObjectValue $release "receiverKind" "")).ToLowerInvariant()
    if (-not $released -or $receiverKind -ne "browser") {
      throw "Receiver lease release response is incomplete"
    }
    $script:BrowserReceiverFallback.receiverLease.release = [pscustomobject][ordered]@{
      released = $true
      receiverKind = $receiverKind
      tokenSha256 = Get-StringSha256 $token
    }
    $script:BrowserReceiverFallback.receiverLease.released = $true
    $script:BrowserReceiverFallback.receiverLease.error = ""
    $script:BrowserReceiverLeaseToken = ""
    Add-Result $ResultId "PASS" "The local acceptance browser receiver lease was released while the desktop shell remained responsive" $script:BrowserReceiverFallback
  } catch {
    $script:BrowserReceiverFallback.receiverLease.error = [string]$_.Exception.Message
    Add-Result $ResultId "FAIL" "The local acceptance browser receiver lease could not be released; final cleanup will retry" $script:BrowserReceiverFallback
  }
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

function Test-MediaTimelineCapacity {
  param(
    [AllowNull()]
    [object]$DurationSeconds,
    [AllowNull()]
    [object]$PositionSeconds,
    [ValidateRange(1, 86400)]
    [double]$MinimumDurationSeconds = 60,
    [ValidateRange(1, 86400)]
    [double]$MinimumRemainingSeconds = 45
  )

  $duration = 0.0
  $durationConverted = $true
  try {
    if ($null -eq $DurationSeconds) {
      $durationConverted = $false
    } else {
      $duration = [Convert]::ToDouble($DurationSeconds, [Globalization.CultureInfo]::InvariantCulture)
    }
  } catch {
    $durationConverted = $false
  }

  $position = 0.0
  $positionConverted = $true
  try {
    if ($null -ne $PositionSeconds) {
      $position = [Convert]::ToDouble($PositionSeconds, [Globalization.CultureInfo]::InvariantCulture)
    }
  } catch {
    $positionConverted = $false
  }

  $pass = $false
  $reasonCode = "duration-unavailable"
  $message = "Media duration is unavailable; metadata may still be loading or the source may be live"
  $remaining = $null

  if (-not $durationConverted) {
    $reasonCode = "duration-unavailable"
    $message = "Media duration is unavailable; metadata may still be loading or the source may be live"
  } elseif ([double]::IsNaN($duration) -or [double]::IsInfinity($duration)) {
    $reasonCode = "duration-not-finite"
    $message = "Media duration is not finite; live or indefinite media cannot prove the VOD acceptance flow"
  } elseif ($duration -le 0) {
    $reasonCode = "duration-unavailable"
    $message = "Media duration is zero or unavailable; metadata may still be loading or the source may be live"
  } elseif (-not $positionConverted) {
    $reasonCode = "position-unavailable"
    $message = "Media position is unavailable, so remaining playback time cannot be proven"
  } elseif ([double]::IsNaN($position) -or [double]::IsInfinity($position)) {
    $reasonCode = "position-not-finite"
    $message = "Media position is not finite, so remaining playback time cannot be proven"
  } elseif ($position -lt 0) {
    $reasonCode = "position-negative"
    $message = "Media position is negative, so remaining playback time cannot be proven"
  } else {
    $remaining = $duration - $position
    if ($duration -lt $MinimumDurationSeconds) {
      $reasonCode = "duration-too-short"
      $message = "Media duration $duration seconds is below the required $MinimumDurationSeconds seconds"
    } elseif ($remaining -lt $MinimumRemainingSeconds) {
      $reasonCode = "remaining-too-short"
      $message = "Media has only $remaining seconds remaining; at least $MinimumRemainingSeconds seconds is required"
    } else {
      $pass = $true
      $reasonCode = "ready"
      $message = "Media has finite duration and enough total and remaining playback time"
    }
  }

  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    message = $message
    durationSeconds = if ($durationConverted) { $duration } else { $null }
    positionSeconds = if ($positionConverted) { $position } else { $null }
    remainingSeconds = $remaining
    minimumDurationSeconds = $MinimumDurationSeconds
    minimumRemainingSeconds = $MinimumRemainingSeconds
  }
}

function Get-NormalizedMediaContentType {
  param([AllowNull()][object]$ContentType)
  $value = ([string]$ContentType).Trim().ToLowerInvariant()
  $separator = $value.IndexOf(";", [StringComparison]::Ordinal)
  if ($separator -ge 0) {
    $value = $value.Substring(0, $separator).Trim()
  }
  switch ($value) {
    "application/x-mpegurl" { return "application/vnd.apple.mpegurl" }
    "audio/mpegurl" { return "application/vnd.apple.mpegurl" }
    "audio/x-mpegurl" { return "application/vnd.apple.mpegurl" }
    "video/mpegurl" { return "application/vnd.apple.mpegurl" }
    "video/x-mpegurl" { return "application/vnd.apple.mpegurl" }
    "video/vnd.mpeg.dash.mpd" { return "application/dash+xml" }
    default { return $value }
  }
}

function Get-MediaTypeFromContentType {
  param([AllowNull()][object]$ContentType)
  $normalized = Get-NormalizedMediaContentType $ContentType
  switch ($normalized) {
    "video/mp4" { return "mp4" }
    "application/vnd.apple.mpegurl" { return "hls" }
    "application/dash+xml" { return "dash" }
    default { return "" }
  }
}

function Get-MediaTypeFromUrl {
  param([AllowNull()][object]$Url)
  $value = ([string]$Url).Trim()
  $cutAt = $value.Length
  foreach ($delimiter in @("?", "#")) {
    $index = $value.IndexOf($delimiter, [StringComparison]::Ordinal)
    if ($index -ge 0 -and $index -lt $cutAt) {
      $cutAt = $index
    }
  }
  if ($cutAt -lt $value.Length) {
    $value = $value.Substring(0, $cutAt)
  }
  $value = $value.ToLowerInvariant()
  if ($value.EndsWith(".m3u8", [StringComparison]::Ordinal)) {
    return "hls"
  }
  if ($value.EndsWith(".mpd", [StringComparison]::Ordinal)) {
    return "dash"
  }
  if ($value.EndsWith(".mp4", [StringComparison]::Ordinal) -or $value.EndsWith(".m4v", [StringComparison]::Ordinal)) {
    return "mp4"
  }
  return ""
}

function Resolve-MediaTypeExpectation {
  param(
    [ValidateSet("auto", "mp4", "hls", "dash")]
    [string]$ExpectedType,
    [AllowNull()][object]$Url,
    [AllowNull()][object]$ContentType
  )
  $requested = $ExpectedType.Trim().ToLowerInvariant()
  $normalizedContentType = Get-NormalizedMediaContentType $ContentType
  $contentTypeMediaType = Get-MediaTypeFromContentType $normalizedContentType
  $urlMediaType = Get-MediaTypeFromUrl $Url
  $resolved = $requested
  $source = "parameter"
  $pass = $true
  $reasonCode = "explicit"
  $message = "Expected media type is explicitly set to $requested"

  if ($requested -eq "auto") {
    if (
      -not [string]::IsNullOrWhiteSpace($contentTypeMediaType) -and
      -not [string]::IsNullOrWhiteSpace($urlMediaType) -and
      $contentTypeMediaType -ne $urlMediaType
    ) {
      $pass = $false
      $resolved = ""
      $source = "conflict"
      $reasonCode = "inference-conflict"
      $message = "Media URL implies $urlMediaType but contentType implies $contentTypeMediaType"
    } elseif (-not [string]::IsNullOrWhiteSpace($contentTypeMediaType)) {
      $resolved = $contentTypeMediaType
      $source = if ([string]::IsNullOrWhiteSpace($urlMediaType)) { "contentType" } else { "contentType+url" }
      $reasonCode = "inferred"
      $message = "Expected media type was inferred as $resolved from $source"
    } elseif (-not [string]::IsNullOrWhiteSpace($urlMediaType)) {
      $resolved = $urlMediaType
      $source = "url"
      $reasonCode = "inferred"
      $message = "Expected media type was inferred as $resolved from the media URL"
    } else {
      $pass = $false
      $resolved = ""
      $source = "unresolved"
      $reasonCode = "inference-unavailable"
      $message = "Expected media type could not be inferred from the media URL or contentType"
    }
  }

  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    message = $message
    requestedType = $requested
    resolvedType = $resolved
    inferenceSource = $source
    mediaUrl = [string]$Url
    normalizedContentType = $normalizedContentType
    contentTypeMediaType = $contentTypeMediaType
    urlMediaType = $urlMediaType
  }
}

function Test-MediaPlaybackContract {
  param(
    [AllowNull()][object]$ResolvedType,
    [AllowNull()][object]$ContentType,
    [AllowNull()][object]$ReceiverPlaybackEngine
  )
  $type = ([string]$ResolvedType).Trim().ToLowerInvariant()
  $actualContentType = Get-NormalizedMediaContentType $ContentType
  $actualEngine = ([string]$ReceiverPlaybackEngine).Trim().ToLowerInvariant()
  $expectedContentType = ""
  $expectedEngine = ""
  switch ($type) {
    "mp4" {
      $expectedContentType = "video/mp4"
      $expectedEngine = "native"
    }
    "hls" {
      $expectedContentType = "application/vnd.apple.mpegurl"
      $expectedEngine = "hls"
    }
    "dash" {
      $expectedContentType = "application/dash+xml"
      $expectedEngine = "dash"
    }
  }
  $knownType = -not [string]::IsNullOrWhiteSpace($expectedContentType)
  $contentTypeMatches = $knownType -and $actualContentType -eq $expectedContentType
  $engineMatches = $knownType -and $actualEngine -eq $expectedEngine
  $pass = $knownType -and $contentTypeMatches -and $engineMatches
  $reasonCode = if (-not $knownType) {
    "expected-type-unresolved"
  } elseif (-not $contentTypeMatches) {
    "content-type-mismatch"
  } elseif (-not $engineMatches) {
    "playback-engine-mismatch"
  } else {
    "ready"
  }
  $message = if ($pass) {
    "$type uses $actualContentType with receiverPlaybackEngine=$actualEngine"
  } elseif (-not $knownType) {
    "Expected media type is unresolved"
  } elseif (-not $contentTypeMatches) {
    "$type requires contentType=$expectedContentType; actual contentType=$actualContentType"
  } else {
    "$type requires receiverPlaybackEngine=$expectedEngine; actual engine=$actualEngine"
  }
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    message = $message
    mediaType = $type
    expectedContentType = $expectedContentType
    actualContentType = $actualContentType
    contentTypeMatches = $contentTypeMatches
    expectedPlaybackEngine = $expectedEngine
    actualPlaybackEngine = $actualEngine
    playbackEngineMatches = $engineMatches
  }
}

function Test-MediaReceiverContract {
  param(
    [ValidateSet("auto", "tauri", "browser")]
    [string]$ExpectedReceiver,
    [AllowNull()][object]$ActualReceiver,
    [ValidateSet("auto", "chrome", "msedge", "brave", "chromium")]
    [string]$ExpectedBrowserName,
    [AllowNull()][object]$ActualBrowserName,
    [bool]$RequireTauri
  )
  $requestedReceiver = $ExpectedReceiver.Trim().ToLowerInvariant()
  $actualReceiver = ([string]$ActualReceiver).Trim().ToLowerInvariant()
  $expectedBrowser = $ExpectedBrowserName.Trim().ToLowerInvariant()
  $actualBrowser = ([string]$ActualBrowserName).Trim().ToLowerInvariant()
  $effectiveExpectedReceiver = $requestedReceiver
  $configurationConflict = $RequireTauri -and $requestedReceiver -eq "browser"
  if ($RequireTauri -and $requestedReceiver -eq "auto") {
    $effectiveExpectedReceiver = "tauri"
  }
  $receiverKnown = @("tauri", "browser") -contains $actualReceiver
  $receiverMatches = $receiverKnown -and (
    $effectiveExpectedReceiver -eq "auto" -or
    $actualReceiver -eq $effectiveExpectedReceiver
  )
  $browserIdentified = @("chrome", "msedge", "brave", "chromium") -contains $actualBrowser
  $browserMatches = $true
  if ($actualReceiver -eq "browser") {
    $browserMatches = $browserIdentified -and (
      $expectedBrowser -eq "auto" -or
      $actualBrowser -eq $expectedBrowser
    )
  } elseif ($effectiveExpectedReceiver -eq "browser") {
    $browserMatches = $false
  }
  $pass = -not $configurationConflict -and $receiverMatches -and $browserMatches
  $reasonCode = if ($configurationConflict) {
    "configuration-conflict"
  } elseif (-not $receiverKnown) {
    "receiver-unknown"
  } elseif (-not $receiverMatches) {
    "receiver-mismatch"
  } elseif (-not $browserIdentified -and $actualReceiver -eq "browser") {
    "browser-unidentified"
  } elseif (-not $browserMatches) {
    "browser-mismatch"
  } else {
    "ready"
  }
  $resolvedExpectedReceiver = if ($effectiveExpectedReceiver -eq "auto" -and $receiverKnown) { $actualReceiver } else { $effectiveExpectedReceiver }
  $message = if ($pass -and $actualReceiver -eq "browser") {
    "Media receiver is browser and the exact browser is $actualBrowser"
  } elseif ($pass) {
    "Media receiver is $actualReceiver"
  } elseif ($configurationConflict) {
    "ExpectedMediaReceiver=browser conflicts with RequireTauriHidden"
  } elseif (-not $receiverMatches) {
    "Media receiver is $actualReceiver; expected $resolvedExpectedReceiver"
  } elseif (-not $browserIdentified) {
    "Media receiver is browser but its executable identity was not established"
  } else {
    "Media receiver browser is $actualBrowser; expected $expectedBrowser"
  }
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    message = $message
    requestedReceiver = $requestedReceiver
    effectiveExpectedReceiver = $resolvedExpectedReceiver
    actualReceiver = $actualReceiver
    receiverMatches = $receiverMatches
    requireTauriHidden = $RequireTauri
    expectedBrowser = $expectedBrowser
    actualBrowser = if ($actualReceiver -eq "browser") { $actualBrowser } else { "" }
    browserIdentified = if ($actualReceiver -eq "browser") { $browserIdentified } else { $null }
    browserMatches = $browserMatches
  }
}

function Test-NumericMediaValue {
  param([AllowNull()][object]$Value)
  return (
    $Value -is [byte] -or
    $Value -is [sbyte] -or
    $Value -is [int16] -or
    $Value -is [uint16] -or
    $Value -is [int32] -or
    $Value -is [uint32] -or
    $Value -is [int64] -or
    $Value -is [uint64] -or
    $Value -is [single] -or
    $Value -is [double] -or
    $Value -is [decimal]
  )
}

function Test-MediaAudioTelemetry {
  param([AllowNull()][object]$Status)
  $mutedProperty = if ($null -eq $Status) { $null } else { $Status.PSObject.Properties["receiverMuted"] }
  $volumeProperty = if ($null -eq $Status) { $null } else { $Status.PSObject.Properties["receiverVolume"] }
  $mutedPresent = $null -ne $mutedProperty
  $volumePresent = $null -ne $volumeProperty
  $mutedValue = if ($mutedPresent) { $mutedProperty.Value } else { $null }
  $volumeValue = if ($volumePresent) { $volumeProperty.Value } else { $null }
  $mutedTypeValid = $mutedPresent -and $mutedValue -is [bool]
  $volumeTypeValid = $volumePresent -and (Test-NumericMediaValue $volumeValue)
  $volume = $null
  $volumeFinite = $false
  $volumeInRange = $false
  if ($volumeTypeValid) {
    $volume = [Convert]::ToDouble($volumeValue, [Globalization.CultureInfo]::InvariantCulture)
    $volumeFinite = -not [double]::IsNaN($volume) -and -not [double]::IsInfinity($volume)
    $volumeInRange = $volumeFinite -and $volume -ge 0.0 -and $volume -le 1.0
  }
  $pass = $mutedTypeValid -and $volumeTypeValid -and $volumeInRange
  $reasonCode = if (-not $mutedPresent) {
    "receiver-muted-missing"
  } elseif (-not $mutedTypeValid) {
    "receiver-muted-invalid"
  } elseif (-not $volumePresent) {
    "receiver-volume-missing"
  } elseif (-not $volumeTypeValid -or -not $volumeFinite) {
    "receiver-volume-invalid"
  } elseif (-not $volumeInRange) {
    "receiver-volume-out-of-range"
  } else {
    "ready"
  }
  $message = if ($pass) {
    "Receiver audio telemetry is present: muted=$mutedValue volume=$volume"
  } else {
    "Receiver audio telemetry is incomplete or invalid: $reasonCode"
  }
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    message = $message
    receiverMutedPresent = $mutedPresent
    receiverMuted = if ($mutedTypeValid) { [bool]$mutedValue } else { $null }
    receiverMutedTypeValid = $mutedTypeValid
    receiverVolumePresent = $volumePresent
    receiverVolume = $volume
    receiverVolumeTypeValid = $volumeTypeValid
    receiverVolumeFinite = $volumeFinite
    receiverVolumeInRange = $volumeInRange
  }
}

function Get-MediaAcceptanceContractEvidence {
  param(
    [object]$Status,
    [object]$WindowResult,
    [string]$ReceiverKind
  )
  $typeResolution = Resolve-MediaTypeExpectation $ExpectedMediaType $MediaUrl (Get-ObjectValue $Status "contentType" "")
  $resolvedType = [string](Get-ObjectValue $typeResolution "resolvedType" "")
  $playback = Test-MediaPlaybackContract `
    $resolvedType `
    (Get-ObjectValue $Status "contentType" "") `
    (Get-ObjectValue $Status "receiverPlaybackEngine" "")
  $assessment = Get-ObjectValue $WindowResult "assessment"
  $window = Get-ObjectValue $assessment "window"
  $actualBrowser = [string](Get-ObjectValue $window "browser" "")
  $receiver = Test-MediaReceiverContract `
    $ExpectedMediaReceiver `
    $ReceiverKind `
    $ExpectedBrowser `
    $actualBrowser `
    ([bool]$RequireTauriHidden)
  $audio = Test-MediaAudioTelemetry $Status
  return [pscustomobject][ordered]@{
    pass = (
      [bool](Get-ObjectValue $typeResolution "pass" $false) -and
      [bool](Get-ObjectValue $playback "pass" $false) -and
      [bool](Get-ObjectValue $receiver "pass" $false) -and
      [bool](Get-ObjectValue $audio "pass" $false)
    )
    status = $Status
    actualBrowser = $actualBrowser
    typeResolution = $typeResolution
    playback = $playback
    receiver = $receiver
    audio = $audio
  }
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

function Wait-MediaTimelineCapacity {
  param(
    [string]$CastId,
    [object]$BaselineStatus,
    [ValidateRange(1, 86400)]
    [double]$MinimumDurationSeconds = 60,
    [ValidateRange(1, 86400)]
    [double]$MinimumRemainingSeconds = 45,
    [int]$TimeoutSeconds = 10
  )

  $baselineHeartbeat = Get-ReceiverHeartbeatEvidence $BaselineStatus
  $baselineTicks = [long](Get-ObjectValue $baselineHeartbeat "utcTicks" 0)
  if ($baselineTicks -le 0) {
    throw "Media timeline gate has no valid receiver heartbeat baseline"
  }

  $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
  $lastStatus = $null
  $lastHeartbeat = $null
  $lastAssessment = $null
  $lastState = ""
  $lastFresh = $false
  do {
    $lastStatus = Get-PresentedMediaStatus $CastId
    $lastHeartbeat = Get-ReceiverHeartbeatEvidence $lastStatus
    $lastState = ([string](Get-ObjectValue $lastStatus "status" "")).ToLowerInvariant()
    $lastFresh = [long](Get-ObjectValue $lastHeartbeat "utcTicks" 0) -gt $baselineTicks
    $lastAssessment = Test-MediaTimelineCapacity `
      (Get-ObjectValue $lastStatus "durationSeconds") `
      (Get-ObjectValue $lastStatus "positionSeconds" 0) `
      $MinimumDurationSeconds `
      $MinimumRemainingSeconds

    if ($lastFresh -and $lastState -eq "playing" -and [bool](Get-ObjectValue $lastAssessment "pass" $false)) {
      return [pscustomobject][ordered]@{
        pass = $true
        reasonCode = "ready"
        message = [string](Get-ObjectValue $lastAssessment "message" "")
        baselineHeartbeat = $baselineHeartbeat
        status = $lastStatus
        heartbeat = $lastHeartbeat
        assessment = $lastAssessment
        fresh = $true
        state = $lastState
      }
    }

    if ($lastFresh -and $lastState -eq "ended") {
      return [pscustomobject][ordered]@{
        pass = $false
        reasonCode = "playback-ended"
        message = "Media ended before the acceptance control and handoff flow could start"
        baselineHeartbeat = $baselineHeartbeat
        status = $lastStatus
        heartbeat = $lastHeartbeat
        assessment = $lastAssessment
        fresh = $true
        state = $lastState
      }
    }
    Start-Sleep -Milliseconds 350
  } while ((Get-Date) -lt $deadline)

  $timeoutReason = [string](Get-ObjectValue $lastAssessment "reasonCode" "duration-unavailable")
  $timeoutMessage = [string](Get-ObjectValue $lastAssessment "message" "Media duration remained unavailable")
  if (-not $lastFresh) {
    $timeoutReason = "heartbeat-not-fresh"
    $timeoutMessage = "No fresh receiver heartbeat was observed while waiting for media duration"
  } elseif ($lastState -ne "playing") {
    $timeoutReason = "playback-not-playing"
    $timeoutMessage = "Media did not remain in the playing state while waiting for duration"
  } elseif ($timeoutReason -eq "duration-unavailable") {
    $timeoutMessage = "Media duration remained unavailable; the source may be live or indefinite"
  }
  return [pscustomobject][ordered]@{
    pass = $false
    reasonCode = $timeoutReason
    message = $timeoutMessage
    baselineHeartbeat = $baselineHeartbeat
    status = $lastStatus
    heartbeat = $lastHeartbeat
    assessment = $lastAssessment
    fresh = $lastFresh
    state = $lastState
  }
}

function Invoke-MediaTimelineGateProbe {
  $cases = @(
    [pscustomobject]@{ name = "blender-vod"; duration = 596.201333; position = 5.0; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "adaptive-vod"; duration = 180.5; position = 20.0; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "exact-boundary"; duration = 60.0; position = 15.0; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "missing-duration"; duration = $null; position = 0.0; expectedPass = $false; expectedReason = "duration-unavailable" },
    [pscustomobject]@{ name = "zero-duration"; duration = 0.0; position = 0.0; expectedPass = $false; expectedReason = "duration-unavailable" },
    [pscustomobject]@{ name = "live"; duration = [double]::PositiveInfinity; position = 0.0; expectedPass = $false; expectedReason = "duration-not-finite" },
    [pscustomobject]@{ name = "too-short"; duration = 59.999; position = 0.0; expectedPass = $false; expectedReason = "duration-too-short" },
    [pscustomobject]@{ name = "remaining-short"; duration = 120.0; position = 75.001; expectedPass = $false; expectedReason = "remaining-too-short" },
    [pscustomobject]@{ name = "bad-position"; duration = 120.0; position = [double]::NaN; expectedPass = $false; expectedReason = "position-not-finite" }
  )
  $failures = 0
  foreach ($case in $cases) {
    $result = Test-MediaTimelineCapacity $case.duration $case.position 60 45
    $actualPass = [bool](Get-ObjectValue $result "pass" $false)
    $actualReason = [string](Get-ObjectValue $result "reasonCode" "")
    if ($actualPass -eq [bool]$case.expectedPass -and $actualReason -eq [string]$case.expectedReason) {
      Write-Host "PASS media timeline probe: $($case.name)"
    } else {
      Write-Host "FAIL media timeline probe: $($case.name) expected pass=$($case.expectedPass) reason=$($case.expectedReason), actual pass=$actualPass reason=$actualReason" -ForegroundColor Red
      $failures++
    }
  }
  if ($failures -gt 0) {
    return 1
  }
  return 0
}

function Invoke-MediaContractProbe {
  $failures = 0
  $receiverCases = @(
    [pscustomobject]@{ name = "auto-tauri"; expectedReceiver = "auto"; actualReceiver = "tauri"; expectedBrowser = "auto"; actualBrowser = ""; requireTauri = $false; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "required-tauri"; expectedReceiver = "tauri"; actualReceiver = "tauri"; expectedBrowser = "chrome"; actualBrowser = ""; requireTauri = $true; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "browser-chrome"; expectedReceiver = "browser"; actualReceiver = "browser"; expectedBrowser = "chrome"; actualBrowser = "chrome"; requireTauri = $false; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "browser-kind-mismatch"; expectedReceiver = "browser"; actualReceiver = "tauri"; expectedBrowser = "chrome"; actualBrowser = ""; requireTauri = $false; expectedPass = $false; expectedReason = "receiver-mismatch" },
    [pscustomobject]@{ name = "browser-name-mismatch"; expectedReceiver = "browser"; actualReceiver = "browser"; expectedBrowser = "chrome"; actualBrowser = "msedge"; requireTauri = $false; expectedPass = $false; expectedReason = "browser-mismatch" },
    [pscustomobject]@{ name = "browser-unidentified"; expectedReceiver = "browser"; actualReceiver = "browser"; expectedBrowser = "auto"; actualBrowser = ""; requireTauri = $false; expectedPass = $false; expectedReason = "browser-unidentified" },
    [pscustomobject]@{ name = "tauri-browser-conflict"; expectedReceiver = "browser"; actualReceiver = "browser"; expectedBrowser = "chrome"; actualBrowser = "chrome"; requireTauri = $true; expectedPass = $false; expectedReason = "configuration-conflict" }
  )
  foreach ($case in $receiverCases) {
    $result = Test-MediaReceiverContract $case.expectedReceiver $case.actualReceiver $case.expectedBrowser $case.actualBrowser ([bool]$case.requireTauri)
    $actualPass = [bool](Get-ObjectValue $result "pass" $false)
    $actualReason = [string](Get-ObjectValue $result "reasonCode" "")
    if ($actualPass -eq [bool]$case.expectedPass -and $actualReason -eq [string]$case.expectedReason) {
      Write-Host "PASS media receiver contract probe: $($case.name)"
    } else {
      Write-Host "FAIL media receiver contract probe: $($case.name) expected pass=$($case.expectedPass) reason=$($case.expectedReason), actual pass=$actualPass reason=$actualReason" -ForegroundColor Red
      $failures++
    }
  }

  $typeResolutionCases = @(
    [pscustomobject]@{ name = "auto-mp4"; requested = "auto"; url = "https://example.test/movie.mp4?token=1"; contentType = "video/mp4"; expectedPass = $true; expectedType = "mp4"; expectedReason = "inferred" },
    [pscustomobject]@{ name = "auto-hls-alias"; requested = "auto"; url = "https://example.test/master.m3u8"; contentType = "application/x-mpegURL; charset=utf-8"; expectedPass = $true; expectedType = "hls"; expectedReason = "inferred" },
    [pscustomobject]@{ name = "auto-dash"; requested = "auto"; url = "https://example.test/manifest.mpd#stream"; contentType = "application/dash+xml"; expectedPass = $true; expectedType = "dash"; expectedReason = "inferred" },
    [pscustomobject]@{ name = "auto-url-only"; requested = "auto"; url = "https://example.test/movie.mp4"; contentType = ""; expectedPass = $true; expectedType = "mp4"; expectedReason = "inferred" },
    [pscustomobject]@{ name = "auto-conflict"; requested = "auto"; url = "https://example.test/movie.mp4"; contentType = "application/dash+xml"; expectedPass = $false; expectedType = ""; expectedReason = "inference-conflict" },
    [pscustomobject]@{ name = "auto-unresolved"; requested = "auto"; url = "https://example.test/media"; contentType = "application/octet-stream"; expectedPass = $false; expectedType = ""; expectedReason = "inference-unavailable" },
    [pscustomobject]@{ name = "explicit-hls"; requested = "hls"; url = "https://example.test/media"; contentType = "application/vnd.apple.mpegurl"; expectedPass = $true; expectedType = "hls"; expectedReason = "explicit" }
  )
  foreach ($case in $typeResolutionCases) {
    $result = Resolve-MediaTypeExpectation $case.requested $case.url $case.contentType
    $actualPass = [bool](Get-ObjectValue $result "pass" $false)
    $actualType = [string](Get-ObjectValue $result "resolvedType" "")
    $actualReason = [string](Get-ObjectValue $result "reasonCode" "")
    if (
      $actualPass -eq [bool]$case.expectedPass -and
      $actualType -eq [string]$case.expectedType -and
      $actualReason -eq [string]$case.expectedReason
    ) {
      Write-Host "PASS media type inference probe: $($case.name)"
    } else {
      Write-Host "FAIL media type inference probe: $($case.name) expected pass=$($case.expectedPass) type=$($case.expectedType) reason=$($case.expectedReason), actual pass=$actualPass type=$actualType reason=$actualReason" -ForegroundColor Red
      $failures++
    }
  }

  $playbackCases = @(
    [pscustomobject]@{ name = "mp4-native"; mediaType = "mp4"; contentType = "video/mp4"; engine = "native"; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "hls-engine"; mediaType = "hls"; contentType = "application/vnd.apple.mpegurl"; engine = "hls"; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "dash-engine"; mediaType = "dash"; contentType = "application/dash+xml"; engine = "dash"; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "mp4-wrong-engine"; mediaType = "mp4"; contentType = "video/mp4"; engine = "hls"; expectedPass = $false; expectedReason = "playback-engine-mismatch" },
    [pscustomobject]@{ name = "dash-wrong-content"; mediaType = "dash"; contentType = "video/mp4"; engine = "dash"; expectedPass = $false; expectedReason = "content-type-mismatch" },
    [pscustomobject]@{ name = "unresolved-playback"; mediaType = ""; contentType = "video/mp4"; engine = "native"; expectedPass = $false; expectedReason = "expected-type-unresolved" }
  )
  foreach ($case in $playbackCases) {
    $result = Test-MediaPlaybackContract $case.mediaType $case.contentType $case.engine
    $actualPass = [bool](Get-ObjectValue $result "pass" $false)
    $actualReason = [string](Get-ObjectValue $result "reasonCode" "")
    if ($actualPass -eq [bool]$case.expectedPass -and $actualReason -eq [string]$case.expectedReason) {
      Write-Host "PASS media playback mapping probe: $($case.name)"
    } else {
      Write-Host "FAIL media playback mapping probe: $($case.name) expected pass=$($case.expectedPass) reason=$($case.expectedReason), actual pass=$actualPass reason=$actualReason" -ForegroundColor Red
      $failures++
    }
  }

  $audioCases = @(
    [pscustomobject]@{ name = "muted-zero"; status = [pscustomobject]@{ receiverMuted = $true; receiverVolume = 0.0 }; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "audible-full"; status = [pscustomobject]@{ receiverMuted = $false; receiverVolume = 1.0 }; expectedPass = $true; expectedReason = "ready" },
    [pscustomobject]@{ name = "muted-missing"; status = [pscustomobject]@{ receiverVolume = 0.5 }; expectedPass = $false; expectedReason = "receiver-muted-missing" },
    [pscustomobject]@{ name = "volume-missing"; status = [pscustomobject]@{ receiverMuted = $false }; expectedPass = $false; expectedReason = "receiver-volume-missing" },
    [pscustomobject]@{ name = "volume-range"; status = [pscustomobject]@{ receiverMuted = $false; receiverVolume = 1.01 }; expectedPass = $false; expectedReason = "receiver-volume-out-of-range" },
    [pscustomobject]@{ name = "muted-string"; status = [pscustomobject]@{ receiverMuted = "false"; receiverVolume = 0.5 }; expectedPass = $false; expectedReason = "receiver-muted-invalid" }
  )
  foreach ($case in $audioCases) {
    $result = Test-MediaAudioTelemetry $case.status
    $actualPass = [bool](Get-ObjectValue $result "pass" $false)
    $actualReason = [string](Get-ObjectValue $result "reasonCode" "")
    if ($actualPass -eq [bool]$case.expectedPass -and $actualReason -eq [string]$case.expectedReason) {
      Write-Host "PASS media audio telemetry probe: $($case.name)"
    } else {
      Write-Host "FAIL media audio telemetry probe: $($case.name) expected pass=$($case.expectedPass) reason=$($case.expectedReason), actual pass=$actualPass reason=$actualReason" -ForegroundColor Red
      $failures++
    }
  }

  if ($failures -gt 0) {
    return 1
  }
  return 0
}

function Invoke-WindowsAcceptanceContractProbe {
  $failures = 0
  $display = [pscustomobject]@{ id = "display-1"; x = 0; y = 0; width = 1920; height = 1080 }
  $foregroundWindow = [pscustomobject]@{
    visible = $true; minimized = $false; isForeground = $true
    foregroundHandle = 101; foregroundProcessId = 10
    handle = 101; processId = 10
    left = 0; top = 0; right = 1920; bottom = 1080
  }
  $backgroundWindow = $foregroundWindow.PSObject.Copy()
  $backgroundWindow.isForeground = $false
  $backgroundWindow.foregroundHandle = 202
  $backgroundWindow.foregroundProcessId = 20
  $foregroundResult = Test-WindowOnDisplay $foregroundWindow $display
  $backgroundResult = Test-WindowOnDisplay $backgroundWindow $display
  if ([bool](Get-ObjectValue $foregroundResult "pass" $false) -and -not [bool](Get-ObjectValue $backgroundResult "pass" $false)) {
    Write-Host "PASS Windows contract probe: foreground HWND gate"
  } else {
    Write-Host "FAIL Windows contract probe: foreground HWND gate" -ForegroundColor Red
    $failures++
  }

  $sidecarBinary = [pscustomobject]@{ found = $true; path = "C:\runtime\caatv-server-a.exe"; version = "sha256:sidecar"; sha256 = "AA"; error = "" }
  $shellBinary = [pscustomobject]@{ found = $true; path = "C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe"; version = "1.0.0"; sha256 = "BB"; error = "" }
  $listener = [pscustomobject]@{
    querySucceeded = $true; baseUrlLoopback = $true; addressContractPass = $true; owningProcessIds = @(200)
    matchedListeners = @([pscustomobject]@{ localAddress = "127.0.0.1"; localPort = 4545; owningProcess = 200; owningProcessCreationFileTime = 2000L })
  }
  $sidecar = [pscustomobject]@{
    querySucceeded = $true; processCount = 1
    processes = @([pscustomobject]@{ processId = 200; parentProcessId = 100; processCreationFileTime = 2000L })
    binaries = @($sidecarBinary)
  }
  $shell = [pscustomobject]@{
    querySucceeded = $true; processCount = 1
    processes = @([pscustomobject]@{ processId = 100; parentProcessId = 50; processCreationFileTime = 1000L })
    binaries = @($shellBinary)
  }
  $runtimeReady = Test-RuntimeLinkContract $listener $sidecar $shell
  $parentMismatchSidecar = [pscustomobject]@{
    querySucceeded = $true; processCount = 1
    processes = @([pscustomobject]@{ processId = 200; parentProcessId = 999; processCreationFileTime = 2000L })
    binaries = @($sidecarBinary)
  }
  $runtimeParentMismatch = Test-RuntimeLinkContract $listener $parentMismatchSidecar $shell
  $duplicateSidecar = [pscustomobject]@{
    querySucceeded = $true; processCount = 2
    processes = @(
      [pscustomobject]@{ processId = 200; parentProcessId = 100; processCreationFileTime = 2000L },
      [pscustomobject]@{ processId = 201; parentProcessId = 100; processCreationFileTime = 2010L }
    )
    binaries = @($sidecarBinary, [pscustomobject]@{ found = $true; path = "C:\runtime\caatv-server-b.exe"; version = "sha256:other"; sha256 = "CC"; error = "" })
  }
  $runtimeAmbiguous = Test-RuntimeLinkContract $listener $duplicateSidecar $shell
  $remoteListener = $listener.PSObject.Copy()
  $remoteListener.baseUrlLoopback = $false
  $runtimeRemote = Test-RuntimeLinkContract $remoteListener $sidecar $shell
  if (
    [bool](Get-ObjectValue $runtimeReady "pass" $false) -and
    -not [bool](Get-ObjectValue $runtimeParentMismatch "pass" $false) -and
    [string](Get-ObjectValue $runtimeParentMismatch "reasonCode" "") -eq "shell-parent-mismatch" -and
    -not [bool](Get-ObjectValue $runtimeAmbiguous "pass" $false) -and
    [string](Get-ObjectValue $runtimeAmbiguous "reasonCode" "") -eq "sidecar-role-ambiguous" -and
    -not [bool](Get-ObjectValue $runtimeRemote "pass" $false) -and
    [string](Get-ObjectValue $runtimeRemote "reasonCode" "") -eq "base-url-not-loopback"
  ) {
    Write-Host "PASS Windows contract probe: listener PID and shell parent binding"
  } else {
    Write-Host "FAIL Windows contract probe: listener PID and shell parent binding" -ForegroundColor Red
    $failures++
  }

  $runtimeSnapshotA = [pscustomobject]@{ listener = $listener; sidecar = $sidecar; desktopShell = $shell; contract = $runtimeReady }
  $runtimeSnapshotB = [pscustomobject]@{ listener = $listener; sidecar = $sidecar; desktopShell = $shell; contract = $runtimeReady }
  $runtimeStable = Test-RuntimeLinkStability $runtimeSnapshotA $runtimeSnapshotB
  $changedContract = $runtimeReady.PSObject.Copy()
  $changedContract.sidecarProcessCreationFileTime = 9999L
  $runtimeChanged = Test-RuntimeLinkStability $runtimeSnapshotA ([pscustomobject]@{ listener = $listener; sidecar = $sidecar; desktopShell = $shell; contract = $changedContract })
  if (
    [bool](Get-ObjectValue $runtimeStable "pass" $false) -and
    -not [bool](Get-ObjectValue $runtimeChanged "pass" $false) -and
    [string](Get-ObjectValue $runtimeChanged "reasonCode" "") -eq "process-identity-changed"
  ) {
    Write-Host "PASS Windows contract probe: stable double-snapshot creation identities"
  } else {
    Write-Host "FAIL Windows contract probe: stable double-snapshot creation identities" -ForegroundColor Red
    $failures++
  }

  if (
    (Test-LoopbackOrWildcardListenerAddress "127.0.0.1") -and
    (Test-LoopbackOrWildcardListenerAddress "[::]") -and
    -not (Test-LoopbackOrWildcardListenerAddress "192.168.1.8")
  ) {
    Write-Host "PASS Windows contract probe: loopback or wildcard listener address contract"
  } else {
    Write-Host "FAIL Windows contract probe: loopback or wildcard listener address contract" -ForegroundColor Red
    $failures++
  }

  $profileProbePath = Join-Path ([IO.Path]::GetTempPath()) "caatv cast page"
  $profilePrefixPath = "${profileProbePath}-prefix"
  $profileQuotedValue = Test-ExactUserDataDirArgument ("chrome.exe --user-data-dir=`"$profileProbePath`" --app=http://127.0.0.1") $profileProbePath
  $profileWholeArgumentQuoted = Test-ExactUserDataDirArgument ("chrome.exe `"--user-data-dir=$profileProbePath`" --app=http://127.0.0.1") $profileProbePath
  $profileSeparateArgument = Test-ExactUserDataDirArgument ("chrome.exe --user-data-dir `"$profileProbePath`" --app=http://127.0.0.1") $profileProbePath
  $profileAfterTerminator = Test-ExactUserDataDirArgument ("chrome.exe -- `"--user-data-dir=$profileProbePath`"") $profileProbePath
  $profileFirstWrongLaterExact = Test-ExactUserDataDirArgument ("chrome.exe `"--user-data-dir=$profilePrefixPath`" `"--user-data-dir=$profileProbePath`"") $profileProbePath
  $profileFirstExactLaterWrong = Test-ExactUserDataDirArgument ("chrome.exe `"--user-data-dir=$profileProbePath`" `"--user-data-dir=$profilePrefixPath`"") $profileProbePath
  $profileEmptyThenExact = Test-ExactUserDataDirArgument ("chrome.exe --user-data-dir `"--user-data-dir=$profileProbePath`"") $profileProbePath
  $profileUppercaseSwitch = Test-ExactUserDataDirArgument ("chrome.exe `"--USER-DATA-DIR=$profileProbePath`"") $profileProbePath
  $profilePrefixLikeThenExact = Test-ExactUserDataDirArgument ("chrome.exe --user-data-directory=ignored `"--user-data-dir=$profileProbePath`"") $profileProbePath
  $profileWholeArgumentQuotedSuffix = Test-ExactUserDataDirArgument ("chrome.exe `"--user-data-dir=$profileProbePath evil`" --app=http://127.0.0.1") $profileProbePath
  $profilePrefix = Test-ExactUserDataDirArgument ("chrome.exe --user-data-dir=`"$profilePrefixPath`" --app=http://127.0.0.1") $profileProbePath
  $profileUnquotedSpaced = Test-ExactUserDataDirArgument ("chrome.exe --user-data-dir=$profileProbePath --app=http://127.0.0.1") $profileProbePath
  $profileUrlFakeFlag = Test-ExactUserDataDirArgument ("chrome.exe `"--app=http://127.0.0.1/?next=--user-data-dir=$profileProbePath`"") $profileProbePath
  $profileOtherQuotedFakeFlag = Test-ExactUserDataDirArgument ("chrome.exe `"--note=prefix --user-data-dir=$profileProbePath suffix`"") $profileProbePath
  if (
    $profileQuotedValue -and
    $profileWholeArgumentQuoted -and
    $profilePrefixLikeThenExact -and
    -not $profileSeparateArgument -and
    -not $profileAfterTerminator -and
    -not $profileFirstWrongLaterExact -and
    -not $profileFirstExactLaterWrong -and
    -not $profileEmptyThenExact -and
    -not $profileUppercaseSwitch -and
    -not $profileWholeArgumentQuotedSuffix -and
    -not $profilePrefix -and
    -not $profileUnquotedSpaced -and
    -not $profileUrlFakeFlag -and
    -not $profileOtherQuotedFakeFlag
  ) {
    Write-Host "PASS Windows contract probe: argv-only exact user-data-dir argument"
  } else {
    Write-Host "FAIL Windows contract probe: argv-only exact user-data-dir argument" -ForegroundColor Red
    $failures++
  }

  $savedBrowsers = $script:InstalledBrowsers
  $probeBrowserPath = Join-Path ([IO.Path]::GetTempPath()) "chrome.exe"
  $script:InstalledBrowsers = @([pscustomobject]@{ name = "chrome"; path = $probeBrowserPath })
  $probeCreation = (Get-Date).ToUniversalTime()
  $probeProcess = [pscustomobject]@{
    ProcessId = 987654; ParentProcessId = 1; CreationDate = $probeCreation
    Name = "chrome.exe"; ExecutablePath = $probeBrowserPath
    CommandLine = "chrome.exe --user-data-dir=`"$profileProbePath`" --app=http://127.0.0.1"
  }
  $probeExpected = Convert-CimBrowserProcessEvidence $probeProcess $profileProbePath
  $exactIdentity = Test-ExactProfileProcessIdentity $probeProcess $probeExpected $profileProbePath
  $wrongPathExpected = $probeExpected.PSObject.Copy()
  $wrongPathExpected.executablePath = Join-Path ([IO.Path]::GetTempPath()) "msedge.exe"
  $wrongPathIdentity = Test-ExactProfileProcessIdentity $probeProcess $wrongPathExpected $profileProbePath
  $script:InstalledBrowsers = $savedBrowsers
  if ([bool](Get-ObjectValue $exactIdentity "pass" $false) -and -not [bool](Get-ObjectValue $wrongPathIdentity "pass" $false)) {
    Write-Host "PASS Windows contract probe: exact browser executable and creation identity"
  } else {
    Write-Host "FAIL Windows contract probe: exact browser executable and creation identity" -ForegroundColor Red
    $failures++
  }

  $buildReady = Test-WindowsBuildContract ([pscustomobject]@{
    productName = "Windows 11 Pro"; productVersion = "10.0.26100.1234"; editionId = "Professional"; displayVersion = "24H2"
    currentBuild = "26100"; updateBuildRevision = 1234; registryError = ""
  })
  $buildMissing = Test-WindowsBuildContract ([pscustomobject]@{
    productName = "Windows 11 Pro"; productVersion = ""; editionId = ""; displayVersion = ""
    currentBuild = "26100"; updateBuildRevision = $null; registryError = ""
  })
  if ([bool](Get-ObjectValue $buildReady "pass" $false) -and -not [bool](Get-ObjectValue $buildMissing "pass" $false)) {
    Write-Host "PASS Windows contract probe: product version, edition, display version, build, and UBR"
  } else {
    Write-Host "FAIL Windows contract probe: product version, edition, display version, build, and UBR" -ForegroundColor Red
    $failures++
  }

  $nsisQueries = @(
    [pscustomobject]@{ name = "HKCU-current-user"; path = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall"; querySucceeded = $true; matchCount = 1 },
    [pscustomobject]@{ name = "HKLM-64"; path = "HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall"; querySucceeded = $true; matchCount = 0 },
    [pscustomobject]@{ name = "HKLM-32"; path = "HKLM:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall"; querySucceeded = $true; matchCount = 0 }
  )
  $nsisMatch = [pscustomobject]@{
    registryViewName = "HKCU-current-user"
    registryViewPath = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall"
  }
  $nsisReadyEvidence = [pscustomobject]@{
    registryQueries = $nsisQueries; matches = @($nsisMatch)
    matchCount = 1; displayNameMatches = $true; installLocationFound = $true
    shellInsideInstallLocation = $true; uninstallExecutableFound = $true
    uninstallInsideInstallLocation = $true; uninstallNameMatches = $true
  }
  $nsisReady = Test-NsisInstallContract $nsisReadyEvidence
  $nsisOutsideEvidence = $nsisReadyEvidence.PSObject.Copy()
  $nsisOutsideEvidence.shellInsideInstallLocation = $false
  $nsisOutside = Test-NsisInstallContract $nsisOutsideEvidence
  $nsisFailedQueries = @(
    [pscustomobject]@{ name = "HKCU-current-user"; path = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall"; querySucceeded = $true; matchCount = 1 },
    [pscustomobject]@{ name = "HKLM-64"; path = "HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall"; querySucceeded = $false; matchCount = 0 },
    [pscustomobject]@{ name = "HKLM-32"; path = "HKLM:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall"; querySucceeded = $true; matchCount = 0 }
  )
  $nsisQueryFailedEvidence = $nsisReadyEvidence.PSObject.Copy()
  $nsisQueryFailedEvidence.registryQueries = $nsisFailedQueries
  $nsisQueryFailed = Test-NsisInstallContract $nsisQueryFailedEvidence
  $nsisDuplicateEvidence = $nsisReadyEvidence.PSObject.Copy()
  $nsisDuplicateEvidence.registryQueries = @($nsisQueries[0], $nsisQueries[0], $nsisQueries[2])
  $nsisDuplicateView = Test-NsisInstallContract $nsisDuplicateEvidence
  $nsisOutsideUninstallerEvidence = $nsisReadyEvidence.PSObject.Copy()
  $nsisOutsideUninstallerEvidence.uninstallInsideInstallLocation = $false
  $nsisOutsideUninstaller = Test-NsisInstallContract $nsisOutsideUninstallerEvidence
  $nsisWrongNameEvidence = $nsisReadyEvidence.PSObject.Copy()
  $nsisWrongNameEvidence.uninstallNameMatches = $false
  $nsisWrongName = Test-NsisInstallContract $nsisWrongNameEvidence
  if (
    [bool](Get-ObjectValue $nsisReady "pass" $false) -and
    -not [bool](Get-ObjectValue $nsisOutside "pass" $false) -and
    -not [bool](Get-ObjectValue $nsisQueryFailed "pass" $false) -and
    [string](Get-ObjectValue $nsisQueryFailed "reasonCode" "") -eq "registry-query-failed" -and
    -not [bool](Get-ObjectValue $nsisDuplicateView "pass" $false) -and
    [string](Get-ObjectValue $nsisDuplicateView "reasonCode" "") -eq "registry-query-set-mismatch" -and
    -not [bool](Get-ObjectValue $nsisOutsideUninstaller "pass" $false) -and
    [string](Get-ObjectValue $nsisOutsideUninstaller "reasonCode" "") -eq "uninstaller-outside-install-location" -and
    -not [bool](Get-ObjectValue $nsisWrongName "pass" $false) -and
    [string](Get-ObjectValue $nsisWrongName "reasonCode" "") -eq "uninstaller-name-mismatch"
  ) {
    Write-Host "PASS Windows contract probe: exact NSIS views, installed shell path, and in-location uninstaller"
  } else {
    Write-Host "FAIL Windows contract probe: exact NSIS views, installed shell path, and in-location uninstaller" -ForegroundColor Red
    $failures++
  }

  $fallbackReady = Test-LocalBrowserReceiverFallbackContract "http://127.0.0.1:4545" "browser" "chrome" $false $false
  $fallbackRemote = Test-LocalBrowserReceiverFallbackContract "http://192.168.1.8:4545" "browser" "chrome" $false $false
  $fallbackTauri = Test-LocalBrowserReceiverFallbackContract "http://127.0.0.1:4545" "browser" "msedge" $true $false
  if (
    [bool](Get-ObjectValue $fallbackReady "pass" $false) -and
    -not [bool](Get-ObjectValue $fallbackRemote "pass" $false) -and
    [string](Get-ObjectValue $fallbackRemote "reasonCode" "") -eq "base-url-not-loopback" -and
    -not [bool](Get-ObjectValue $fallbackTauri "pass" $false) -and
    [string](Get-ObjectValue $fallbackTauri "reasonCode" "") -eq "tauri-receiver-conflict"
  ) {
    Write-Host "PASS Windows contract probe: local-only Chrome/Edge receiver fallback"
  } else {
    Write-Host "FAIL Windows contract probe: local-only Chrome/Edge receiver fallback" -ForegroundColor Red
    $failures++
  }

  if ($failures -gt 0) {
    return 1
  }
  return 0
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
    return $false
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
    return $false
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
    return $false
  }
  return $true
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
    Add-Result "$Mode.handoff.window" "PASS" "$Mode has exactly one visible large cast window, it is the Windows foreground HWND, and it moved to $(Get-DisplayLabel $Display)" $windowResult
  } else {
    Add-Result "$Mode.handoff.window" "FAIL" "$Mode did not have exactly one presented foreground cast HWND on $(Get-DisplayLabel $Display)" @{ expectedCastId = $CastId; actualCastId = Get-ObjectValue $verifiedStatus "id" ""; window = $windowResult }
  }
  $handoffReady = (
    $responseMatches -and
    $sameCast -and
    $presentationReady -and
    [bool](Get-ObjectValue $statusDisplay "pass" $false) -and
    [bool](Get-ObjectValue $windowResult "pass" $false)
  )
  if ($handoffReady) {
    Register-NegativeCoordinateCoverage $Mode "handoff" $CastId $Display $verifiedStatus $windowResult
  }
  if (-not $handoffReady) {
    Add-Result "$Mode.handoff.visible" "SKIP" "$Mode handoff manual confirmation was skipped because exact target-screen evidence failed"
  } elseif ($Mode -eq "page") {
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
    $tauriTrayHidden = -not [bool](Get-ObjectValue $script:PreTauriWindow "visible" $false)
    if ($UseLocalBrowserReceiverFallback) {
      Add-Result "media.tauri.precondition" "PASS" "The desktop shell is running and remains responsive while a local acceptance lease selects the browser receiver" $script:PreTauriWindow
    } elseif ($RequireTauriTrayHidden -and $tauriTrayHidden) {
      Add-Result "media.tauri.precondition" "PASS" "Tauri is not visible and therefore satisfies the strict tray-hidden precondition" $script:PreTauriWindow
      Confirm-ManualCheck "media.tauri.hidden-duration" "Was Tauri hidden from the desktop through its tray behavior for at least two minutes before this run?"
    } elseif ($RequireTauriTrayHidden) {
      Add-Result "media.tauri.precondition" "FAIL" "Tauri is still visible or only minimized; use the tray hide action before a -RequireTauriTrayHidden run" $script:PreTauriWindow
    } elseif ($tauriHidden) {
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
  if ($UseLocalBrowserReceiverFallback) {
    Enter-LocalBrowserReceiverFallback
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
  if ($UseLocalBrowserReceiverFallback) {
    Select-LocalBrowserReceiver $castID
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
    Add-Result "media.display.window" "PASS" "Exactly one visible large media window is the Windows foreground HWND on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  } else {
    Add-Result "media.display.window" "FAIL" "Media did not have exactly one presented foreground HWND on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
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
    $timelineResult = $null
    try {
      Write-Step "Verify finite media duration and acceptance time budget"
      $timelineResult = Wait-MediaTimelineCapacity $castID $verifiedStatus 60 45 ([Math]::Min($WaitSeconds, 12))
    } catch {
      $timelineResult = [pscustomobject][ordered]@{
        pass = $false
        reasonCode = "timeline-probe-error"
        message = [string]$_.Exception.Message
        status = $verifiedStatus
      }
    }
    $timelinePassed = [bool](Get-ObjectValue $timelineResult "pass" $false)
    $contractStatus = Get-ObjectValue $timelineResult "status" $verifiedStatus
    $contractEvidence = Get-MediaAcceptanceContractEvidence $contractStatus $windowResult $verifiedReceiverKind
    $script:ResolvedMediaType = Get-ObjectValue $contractEvidence "typeResolution"
    $script:MediaReceiverContract = Get-ObjectValue $contractEvidence "receiver"
    $typeResolution = Get-ObjectValue $contractEvidence "typeResolution"
    $playbackContract = Get-ObjectValue $contractEvidence "playback"
    $receiverContract = Get-ObjectValue $contractEvidence "receiver"
    $audioTelemetry = Get-ObjectValue $contractEvidence "audio"
    $script:MediaPlaybackContract = $playbackContract
    $script:MediaAudioTelemetry = $audioTelemetry

    if ([bool](Get-ObjectValue $typeResolution "pass" $false)) {
      Add-Result "media.type.resolve" "PASS" ([string](Get-ObjectValue $typeResolution "message" "Media type resolved")) $typeResolution
    } else {
      Add-Result "media.type.resolve" "FAIL" ([string](Get-ObjectValue $typeResolution "message" "Media type could not be resolved")) $typeResolution
    }
    if ([bool](Get-ObjectValue $playbackContract "pass" $false)) {
      Add-Result "media.playback.contract" "PASS" ([string](Get-ObjectValue $playbackContract "message" "Media playback contract matched")) $playbackContract
    } else {
      Add-Result "media.playback.contract" "FAIL" ([string](Get-ObjectValue $playbackContract "message" "Media playback contract did not match")) $playbackContract
    }
    if ([bool](Get-ObjectValue $receiverContract "pass" $false)) {
      Add-Result "media.receiver.contract" "PASS" ([string](Get-ObjectValue $receiverContract "message" "Media receiver contract matched")) $receiverContract
    } else {
      Add-Result "media.receiver.contract" "FAIL" ([string](Get-ObjectValue $receiverContract "message" "Media receiver contract did not match")) $receiverContract
    }
    if ([bool](Get-ObjectValue $audioTelemetry "pass" $false)) {
      Add-Result "media.audio.telemetry" "PASS" ([string](Get-ObjectValue $audioTelemetry "message" "Receiver audio telemetry is valid")) $audioTelemetry
    } else {
      Add-Result "media.audio.telemetry" "FAIL" ([string](Get-ObjectValue $audioTelemetry "message" "Receiver audio telemetry is invalid")) $audioTelemetry
    }

    if ($timelinePassed) {
      Add-Result "media.timeline" "PASS" "Receiver reported a finite VOD duration with at least 60 seconds total and 45 seconds remaining" $timelineResult
    } else {
      $timelineMessage = [string](Get-ObjectValue $timelineResult "message" "Media duration and remaining time could not be proven")
      Add-Result "media.timeline" "FAIL" "Media duration gate failed: $timelineMessage" $timelineResult
    }

    if ($timelinePassed -and [bool](Get-ObjectValue $contractEvidence "pass" $false)) {
      $controlsPassed = [bool](Invoke-MediaPlaybackControlCheck $castID)
      if ($controlsPassed) {
        Add-Result "media.controls" "PASS" "Pause, seek, and resume were all confirmed by fresh receiver heartbeats"
        Confirm-ManualCheck "media.visible" "Without clicking, typing, or changing volume on the PC, is the sample visibly playing on $(Get-DisplayLabel $script:SelectedStartDisplay) with usable picture and sound? If sound needs recovery or adjustment, use only the phone controls before answering."
        Invoke-HandoffCheck "media" $castID $verifiedReceiverKind $script:SelectedHandoffDisplay
      } else {
        Add-Result "media.controls" "FAIL" "The exact pause, seek, and resume chain did not complete"
        Add-Result "media.visible" "SKIP" "Manual playback confirmation was skipped because the exact control chain failed"
        Add-Result "media.handoff" "SKIP" "Media handoff was skipped because the exact control chain failed"
      }
    } else {
      Add-Result "media.controls" "SKIP" "Pause, seek, and resume were skipped because the timeline or media receiver contract gate failed" $contractEvidence
      Add-Result "media.visible" "SKIP" "Manual playback confirmation was skipped because the timeline or media receiver contract gate failed" $contractEvidence
      Add-Result "media.handoff" "SKIP" "Media handoff was skipped because the timeline or media receiver contract gate failed" $contractEvidence
    }
  } else {
    Add-Result "media.timeline" "SKIP" "Media timeline was not evaluated because exact presented playback with one unique receiver window was not established"
    Add-Result "media.type.resolve" "SKIP" "Media type was not accepted because exact presented playback was not established"
    Add-Result "media.playback.contract" "SKIP" "Playback engine was not accepted because exact presented playback was not established"
    Add-Result "media.receiver.contract" "SKIP" "Media receiver ownership was not accepted because exact presented playback was not established"
    Add-Result "media.audio.telemetry" "SKIP" "Audio telemetry was not accepted because exact presented playback was not established"
    Add-Result "media.controls" "FAIL" "Pause, seek, and resume checks were not started because exact presented playback with one unique receiver window was not established" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $verifiedStatus "id" ""; state = $verifiedState; presentationReady = $verifiedPresentationReady; window = $windowResult }
    Add-Result "media.visible" "SKIP" "Manual playback confirmation was skipped because exact presented playback was not established"
    Add-Result "media.handoff" "SKIP" "Media handoff was skipped because exact presented playback was not established"
  }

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
  if ($UseLocalBrowserReceiverFallback) {
    Select-LocalBrowserPage $castID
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
    Add-Result "page.display.window" "PASS" "Exactly one visible large page window is the Windows foreground HWND on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  } else {
    Add-Result "page.display.window" "FAIL" "Page did not have exactly one presented foreground HWND on $(Get-DisplayLabel $script:SelectedStartDisplay)" $windowResult
  }
  if ($verifiedSameCast) {
    Assert-BrowserExpectation "page.browser" $windowResult "Page cast"
  } else {
    Add-Result "page.browser" "FAIL" "Browser ownership cannot be evaluated from another cast session" @{ expectedCastId = $castID; actualCastId = Get-ObjectValue $verifiedStatus "id" "" }
  }
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $statusDisplay "pass" $false) -and [bool](Get-ObjectValue $windowResult "pass" $false)) {
    Register-NegativeCoordinateCoverage "page" "start" $castID $script:SelectedStartDisplay $verifiedStatus $windowResult
  }
  if ($verifiedSameCast -and $verifiedPresentationReady -and [bool](Get-ObjectValue $statusDisplay "pass" $false) -and [bool](Get-ObjectValue $windowResult "pass" $false)) {
    Confirm-ManualCheck "page.visible" "Is the real page content full-screen on $(Get-DisplayLabel $script:SelectedStartDisplay), and can the phone touchpad click, scroll, and type in that dedicated page window?"
    Invoke-HandoffCheck "page" $castID "browser" $script:SelectedHandoffDisplay
  } else {
    Add-Result "page.visible" "SKIP" "Manual page confirmation was skipped because exact presented page evidence was not established"
    Add-Result "page.handoff" "SKIP" "Page handoff was skipped because exact presented page evidence was not established"
  }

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

function Wait-ProcessPatternGone {
  param(
    [string]$NamePattern,
    [int]$TimeoutSeconds
  )
  $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
  $last = $null
  do {
    $last = Get-CimProcessesByName $NamePattern
    $processes = @((Get-ObjectValue $last "processes" @()))
    if ([bool](Get-ObjectValue $last "querySucceeded" $false) -and $processes.Count -eq 0) {
      return $last
    }
    Start-Sleep -Milliseconds 400
  } while ((Get-Date) -lt $deadline)
  return $last
}

function Wait-CaatvAPIUnavailable {
  param([int]$TimeoutSeconds)
  $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
  $lastError = ""
  do {
    try {
      Invoke-CaatvJson "GET" "/api/cast/status" $null 2 | Out-Null
    } catch {
      $lastError = [string]$_.Exception.Message
      return [pscustomobject][ordered]@{ unavailable = $true; error = $lastError }
    }
    Start-Sleep -Milliseconds 400
  } while ((Get-Date) -lt $deadline)
  return [pscustomobject][ordered]@{ unavailable = $false; error = $lastError }
}

function Add-ExitProcessResult {
  param(
    [string]$Id,
    [string]$Label,
    [object]$Query
  )
  $querySucceeded = [bool](Get-ObjectValue $Query "querySucceeded" $false)
  $processes = @((Get-ObjectValue $Query "processes" @()))
  if (-not $querySucceeded) {
    Add-Result $Id "FAIL" "$Label cleanup could not be verified because Win32_Process query failed" $Query
  } elseif ($processes.Count -eq 0) {
    Add-Result $Id "PASS" "$Label processes are gone after desktop exit" $Query
  } else {
    Add-Result $Id "FAIL" "$Label processes remain after desktop exit" @{ processIds = @($processes | ForEach-Object { $_.ProcessId }); query = $Query }
  }
}

function Invoke-ExitCleanupAcceptance {
  if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw "Exit cleanup acceptance must run on a real Windows desktop"
  }
  $exitBaseURI = New-Object Uri($BaseUrl)
  if (-not $exitBaseURI.IsAbsoluteUri -or -not $exitBaseURI.IsLoopback -or $exitBaseURI.Port -le 0) {
    throw "BaseUrl must be an absolute loopback URL with an explicit TCP port"
  }
  if ($NonInteractive) {
    throw "ExitCleanupOnly requires an interactive operator to exit CAATV Desktop from the tray"
  }
  $script:InstalledBrowsers = @(Find-InstalledChromiumBrowsers)
  $script:Bootstrap = Invoke-CaatvJson "GET" "/api/bootstrap" $null 10
  $platform = ([string](Get-ObjectValue $script:Bootstrap "platform" "")).ToLowerInvariant()
  $executor = ([string](Get-ObjectValue $script:Bootstrap "executor" "")).ToLowerInvariant()
  if ($platform -ne "windows" -or $executor -ne "windows") {
    throw "CAATV must report platform=windows and executor=windows before exit cleanup acceptance"
  }
  Add-Result "host.windows" "PASS" "CAATV is running with the Windows executor before exit cleanup" @{ platform = $platform; executor = $executor }
  $preStatus = Invoke-CaatvJson "GET" "/api/cast/status" $null 5
  $active = [bool](Get-ObjectValue $preStatus "active" $false)
  $presented = ([string](Get-ObjectValue $preStatus "presentationStatus" "")).ToLowerInvariant() -eq "presented"
  $castID = [string](Get-ObjectValue $preStatus "id" "")
  if (-not $active -or -not $presented -or [string]::IsNullOrWhiteSpace($castID)) {
    Add-Result "exit.precondition" "FAIL" "Start a real presented media or page cast before running -ExitCleanupOnly" $preStatus
    return
  }
  Add-Result "exit.precondition" "PASS" "A real presented cast is active before the desktop exit" $preStatus

  $script:Displays = @((Get-ObjectValue $script:Bootstrap "displays" @()))
  $script:NegativeDisplays = @($script:Displays | Where-Object {
    [int](Get-ObjectValue $_ "x" 0) -lt 0 -or [int](Get-ObjectValue $_ "y" 0) -lt 0
  })
  $script:InstalledBrowsers = @(Find-InstalledChromiumBrowsers)
  Initialize-AcceptanceProvenance

  Write-Host ""
  Write-Host "Exit CAATV Desktop from its tray menu now. Do not stop the cast from the phone first." -ForegroundColor Yellow
  $answer = ""
  try {
    $answer = (Read-Host "After choosing Exit, type EXIT here").Trim().ToLowerInvariant()
  } catch {
    $answer = ""
  }
  if ($answer -ne "exit") {
    Add-Result "exit.operator" "FAIL" "The operator did not confirm that the tray Exit action was used"
    return
  }
  Add-Result "exit.operator" "PASS" "The operator confirmed the tray Exit action while cast $castID was active"

  $api = Wait-CaatvAPIUnavailable $ExitWaitSeconds
  if ([bool](Get-ObjectValue $api "unavailable" $false)) {
    Add-Result "exit.status" "PASS" "The packaged sidecar API stopped after desktop exit" @{ castId = $castID; preStatus = $preStatus; observation = $api }
  } else {
    Add-Result "exit.status" "FAIL" "The CAATV API remained reachable after desktop exit" @{ castId = $castID; preStatus = $preStatus; observation = $api }
  }

  Add-ExitProcessResult "exit.desktop-shell" "Desktop shell" (Wait-ProcessPatternGone "^caatv-desktop-shell\.exe$" $ExitWaitSeconds)
  Add-ExitProcessResult "exit.sidecar" "Sidecar" (Wait-ProcessPatternGone "^caatv-server(?:-[^.]+)?\.exe$" $ExitWaitSeconds)
  Add-ExitProcessResult "exit.receiver-process" "Dedicated receiver profile" (Wait-ProfileProcessesGone "caatv-cast-receiver" $ExitWaitSeconds)
  Add-ExitProcessResult "exit.page-process" "Dedicated page profile" (Wait-ProfileProcessesGone "caatv-cast-page" $ExitWaitSeconds)
}

function Get-WindowsBuildEvidence {
  $registry = $null
  $registryError = $null
  try {
    $registry = Get-ItemProperty -LiteralPath "HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion" -ErrorAction Stop
  } catch {
    $registryError = [string]$_.Exception.Message
  }
  $currentBuild = [string](Get-ObjectValue $registry "CurrentBuildNumber" "")
  $ubr = Get-ObjectValue $registry "UBR"
  return [pscustomobject][ordered]@{
    versionString = [Environment]::OSVersion.VersionString
    productVersion = [Environment]::OSVersion.Version.ToString()
    productName = [string](Get-ObjectValue $registry "ProductName" "")
    editionId = [string](Get-ObjectValue $registry "EditionID" "")
    displayVersion = [string](Get-ObjectValue $registry "DisplayVersion" "")
    releaseId = [string](Get-ObjectValue $registry "ReleaseId" "")
    currentBuild = $currentBuild
    updateBuildRevision = $ubr
    fullBuild = if (-not [string]::IsNullOrWhiteSpace($currentBuild) -and $null -ne $ubr) { "$currentBuild.$ubr" } else { "" }
    registryError = $registryError
  }
}

function Test-WindowsBuildContract {
  param([object]$Evidence)
  $ubr = Get-ObjectValue $Evidence "updateBuildRevision"
  $ubrValid = $false
  try {
    $ubrValid = $null -ne $ubr -and [Convert]::ToInt64($ubr, [Globalization.CultureInfo]::InvariantCulture) -ge 0
  } catch {
    $ubrValid = $false
  }
  $pass = (
    [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "registryError" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "productName" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "productVersion" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "editionId" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "displayVersion" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "currentBuild" "")) -and
    $ubrValid
  )
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = if ($pass) { "ready" } else { "windows-build-incomplete" }
    ubrValid = $ubrValid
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

function Get-ExecutableFileEvidence {
  param(
    [string]$Role,
    [AllowNull()][object]$Path,
    [AllowNull()][object]$ProcessId = $null,
    [string]$ProcessName = ""
  )
  $resolvedPath = ([string]$Path).Trim()
  $found = $false
  $sha256 = ""
  $fileVersion = ""
  $productVersion = ""
  $versionValue = ""
  $versionSource = ""
  $errors = @()
  try {
    if ([string]::IsNullOrWhiteSpace($resolvedPath)) {
      throw "Executable path is unavailable"
    }
    $resolvedPath = (Resolve-Path -LiteralPath $resolvedPath -ErrorAction Stop).Path
    if (-not (Test-Path -LiteralPath $resolvedPath -PathType Leaf)) {
      throw "Executable path is not a file"
    }
    $found = $true
  } catch {
    $errors += [string]$_.Exception.Message
  }
  if ($found) {
    try {
      $versionInfo = [Diagnostics.FileVersionInfo]::GetVersionInfo($resolvedPath)
      $fileVersion = [string]$versionInfo.FileVersion
      $productVersion = [string]$versionInfo.ProductVersion
      $versionValue = if (-not [string]::IsNullOrWhiteSpace($productVersion)) { $productVersion } else { $fileVersion }
      if (-not [string]::IsNullOrWhiteSpace($versionValue)) {
        $versionSource = if (-not [string]::IsNullOrWhiteSpace($productVersion)) { "product-version" } else { "file-version" }
      }
    } catch {
      $errors += [string]$_.Exception.Message
    }
    try {
      $sha256 = [string](Get-ObjectValue (Get-FileHash -LiteralPath $resolvedPath -Algorithm SHA256 -ErrorAction Stop) "Hash" "")
      if ([string]::IsNullOrWhiteSpace($sha256)) {
        throw "Executable SHA256 is empty"
      }
    } catch {
      $errors += [string]$_.Exception.Message
    }
    if ([string]::IsNullOrWhiteSpace($versionValue) -and -not [string]::IsNullOrWhiteSpace($sha256)) {
      $versionValue = "sha256:$($sha256.Substring(0, [Math]::Min(12, $sha256.Length)).ToLowerInvariant())"
      $versionSource = "sha256-content-id"
    }
  }
  return [pscustomobject][ordered]@{
    role = $Role
    processId = $ProcessId
    processName = $ProcessName
    executable = if ([string]::IsNullOrWhiteSpace($resolvedPath)) { "" } else { [IO.Path]::GetFileName($resolvedPath) }
    path = $resolvedPath
    found = $found
    version = $versionValue
    versionSource = $versionSource
    fileVersion = $fileVersion
    productVersion = $productVersion
    sha256 = $sha256
    error = ($errors -join "; ")
  }
}

function Get-ProcessExecutableEvidence {
  param(
    [string]$Role,
    [string]$NamePattern
  )
  $query = Get-CimProcessesByName $NamePattern
  $processes = @((Get-ObjectValue $query "processes" @()))
  $summaries = @()
  $binaries = @()
  $seenPaths = @{}
  foreach ($process in $processes) {
    $processID = [int](Get-ObjectValue $process "ProcessId" 0)
    $processName = [string](Get-ObjectValue $process "Name" "")
    $path = [string](Get-ObjectValue $process "ExecutablePath" "")
    $pathError = ""
    if ([string]::IsNullOrWhiteSpace($path) -and $processID -gt 0) {
      try {
        $nativeProcess = Get-Process -Id $processID -ErrorAction Stop
        $path = [string](Get-ObjectValue $nativeProcess "Path" "")
      } catch {
        $pathError = [string]$_.Exception.Message
      }
    }
    $summaries += [pscustomobject][ordered]@{
      processId = $processID
      parentProcessId = [int](Get-ObjectValue $process "ParentProcessId" 0)
      processCreationFileTime = Get-ProcessCreationFileTime $processID (Get-ObjectValue $process "CreationDate")
      name = $processName
      executablePath = $path
      commandLine = [string](Get-ObjectValue $process "CommandLine" "")
      pathError = $pathError
    }
    $pathKey = $path.Trim().ToLowerInvariant()
    if ([string]::IsNullOrWhiteSpace($pathKey)) {
      $missingEvidence = Get-ExecutableFileEvidence $Role "" $processID $processName
      if (-not [string]::IsNullOrWhiteSpace($pathError)) {
        $missingEvidence.error = "$($missingEvidence.error); $pathError".Trim("; ")
      }
      $binaries += $missingEvidence
    } elseif (-not $seenPaths.ContainsKey($pathKey)) {
      $seenPaths[$pathKey] = $true
      $binaries += Get-ExecutableFileEvidence $Role $path $processID $processName
    }
  }
  return [pscustomobject][ordered]@{
    role = $Role
    querySucceeded = [bool](Get-ObjectValue $query "querySucceeded" $false)
    processCount = $processes.Count
    processes = $summaries
    binaries = $binaries
    error = Get-ObjectValue $query "error"
  }
}

function Test-ExecutableEvidenceComplete {
  param([object]$Evidence)
  return (
    $null -ne $Evidence -and
    [bool](Get-ObjectValue $Evidence "found" $false) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "path" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "version" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "sha256" "")) -and
    [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $Evidence "error" ""))
  )
}

function Test-LoopbackOrWildcardListenerAddress {
  param([AllowNull()][object]$Address)
  $value = ([string]$Address).Trim()
  if ([string]::IsNullOrWhiteSpace($value)) {
    return $false
  }
  if ($value -match '^\[([^\]]+)\](?::\d+)?$') {
    $value = [string]$Matches[1]
  } elseif ($value -match '^([^:]+):\d+$') {
    $value = [string]$Matches[1]
  }
  $value = $value.Trim('[', ']')
  if (@("*", "0.0.0.0", "::") -contains $value) {
    return $true
  }
  $addressValue = $null
  if (-not [Net.IPAddress]::TryParse($value, [ref]$addressValue)) {
    return $false
  }
  return [Net.IPAddress]::IsLoopback($addressValue)
}

function Get-ListenerProcessCreationFileTime {
  param([int]$ProcessId)
  if ($ProcessId -le 0) {
    return 0L
  }
  try {
    $process = @(Get-CimInstance Win32_Process -Filter ("ProcessId = {0}" -f $ProcessId) -ErrorAction Stop | Select-Object -First 1)[0]
    if ($null -eq $process) {
      return 0L
    }
    return Get-ProcessCreationFileTime $ProcessId (Get-ObjectValue $process "CreationDate")
  } catch {
    return 0L
  }
}

function Get-BaseUrlListenerEvidence {
  $uri = $null
  try {
    $uri = New-Object Uri($BaseUrl)
    if (-not $uri.IsAbsoluteUri -or $uri.Port -le 0) {
      throw "BaseUrl must be an absolute URL with a TCP port"
    }
  } catch {
    return [pscustomobject][ordered]@{
      querySucceeded = $false
      baseUrl = $BaseUrl
      baseUrlLoopback = $false
      addressContractPass = $false
      port = 0
      method = "uri"
      listeners = @()
      matchedListeners = @()
      owningProcessIds = @()
      error = [string]$_.Exception.Message
    }
  }

  $port = [int]$uri.Port
  $listeners = @()
  $queryMethod = "Get-NetTCPConnection"
  $queryError = ""
  try {
    if ($null -eq (Get-Command Get-NetTCPConnection -ErrorAction SilentlyContinue)) {
      throw "Get-NetTCPConnection is unavailable"
    }
    $listeners = @(
      Get-NetTCPConnection -LocalPort $port -ErrorAction Stop |
        Where-Object { ([string](Get-ObjectValue $_ "State" "")).ToLowerInvariant() -eq "listen" } |
        ForEach-Object {
          [pscustomobject][ordered]@{
            localAddress = [string](Get-ObjectValue $_ "LocalAddress" "")
            localPort = [int](Get-ObjectValue $_ "LocalPort" 0)
            owningProcess = [int](Get-ObjectValue $_ "OwningProcess" 0)
          }
        }
    )
  } catch {
    $queryError = [string]$_.Exception.Message
    $queryMethod = "netstat"
    try {
      $escapedPort = [Regex]::Escape([string]$port)
      $listeners = @(
        & netstat.exe -ano -p TCP 2>$null |
          Where-Object { $_ -match "^\s*TCP\s+\S+:$escapedPort\s+\S+\s+LISTENING\s+(\d+)\s*$" } |
          ForEach-Object {
            $line = [string]$_
            $processID = 0
            if ($line -match "^\s*TCP\s+(\S+:$escapedPort)\s+\S+\s+LISTENING\s+(\d+)\s*$") {
              $processID = [int]$Matches[2]
              [pscustomobject][ordered]@{
                localAddress = ([string]$Matches[1] -replace ":$escapedPort$", "")
                localPort = $port
                owningProcess = $processID
              }
            }
          }
      )
      if ($listeners.Count -eq 0) {
        throw "No listening TCP socket was found for BaseUrl port $port"
      }
      $queryError = ""
    } catch {
      $fallbackError = [string]$_.Exception.Message
      if (-not [string]::IsNullOrWhiteSpace($queryError)) {
        $queryError = "$queryError; $fallbackError"
      } else {
        $queryError = $fallbackError
      }
    }
  }
  $listeners = @($listeners | ForEach-Object {
    $processID = [int](Get-ObjectValue $_ "owningProcess" 0)
    [pscustomobject][ordered]@{
      localAddress = [string](Get-ObjectValue $_ "localAddress" "")
      localPort = [int](Get-ObjectValue $_ "localPort" 0)
      owningProcess = $processID
      owningProcessCreationFileTime = Get-ListenerProcessCreationFileTime $processID
      addressAllowed = Test-LoopbackOrWildcardListenerAddress (Get-ObjectValue $_ "localAddress" "")
    }
  })
  $allowedListeners = @($listeners | Where-Object { [bool](Get-ObjectValue $_ "addressAllowed" $false) })
  $matchedListeners = @($allowedListeners | Group-Object {
    "$(Get-ObjectValue $_ 'owningProcess' 0)|$(Get-ObjectValue $_ 'owningProcessCreationFileTime' 0)"
  } | ForEach-Object { @($_.Group)[0] })
  $rejectedListeners = @($listeners | Where-Object { -not [bool](Get-ObjectValue $_ "addressAllowed" $false) })
  $baseUrlLoopback = $uri.IsLoopback
  $addressContractPass = $baseUrlLoopback -and $listeners.Count -gt 0 -and $rejectedListeners.Count -eq 0
  $owningProcessIDs = @(
    $matchedListeners |
      ForEach-Object { [int](Get-ObjectValue $_ "owningProcess" 0) } |
      Where-Object { $_ -gt 0 } |
      Sort-Object -Unique
  )
  return [pscustomobject][ordered]@{
    querySucceeded = $addressContractPass -and [string]::IsNullOrWhiteSpace($queryError)
    baseUrl = $BaseUrl
    host = [string]$uri.Host
    baseUrlLoopback = $baseUrlLoopback
    addressContractPass = $addressContractPass
    port = $port
    method = $queryMethod
    listeners = $listeners
    allowedListeners = $allowedListeners
    matchedListeners = $matchedListeners
    owningProcessIds = $owningProcessIDs
    error = $queryError
  }
}

function Test-RuntimeLinkContract {
  param(
    [object]$Listener,
    [object]$Sidecar,
    [object]$DesktopShell
  )
  $listenerPIDs = @((Get-ObjectValue $Listener "owningProcessIds" @()))
  $sidecarProcesses = @((Get-ObjectValue $Sidecar "processes" @()))
  $sidecarBinaries = @((Get-ObjectValue $Sidecar "binaries" @()))
  $shellProcesses = @((Get-ObjectValue $DesktopShell "processes" @()))
  $shellBinaries = @((Get-ObjectValue $DesktopShell "binaries" @()))
  $listenerPID = if ($listenerPIDs.Count -eq 1) { [int]$listenerPIDs[0] } else { 0 }
  $listenerCreationValues = @(
    @((Get-ObjectValue $Listener "matchedListeners" @())) |
      Where-Object { [int](Get-ObjectValue $_ "owningProcess" 0) -eq $listenerPID } |
      ForEach-Object { [long](Get-ObjectValue $_ "owningProcessCreationFileTime" 0) } |
      Where-Object { $_ -gt 0 } |
      Sort-Object -Unique
  )
  $listenerCreation = if ($listenerCreationValues.Count -eq 1) { [long]$listenerCreationValues[0] } else { 0L }
  $linkedSidecars = @($sidecarProcesses | Where-Object { [int](Get-ObjectValue $_ "processId" 0) -eq $listenerPID })
  $linkedSidecar = if ($linkedSidecars.Count -eq 1) { $linkedSidecars[0] } else { $null }
  $sidecarCreation = [long](Get-ObjectValue $linkedSidecar "processCreationFileTime" 0)
  $parentPID = [int](Get-ObjectValue $linkedSidecar "parentProcessId" 0)
  $linkedShells = @($shellProcesses | Where-Object { [int](Get-ObjectValue $_ "processId" 0) -eq $parentPID })
  $linkedShell = if ($linkedShells.Count -eq 1) { $linkedShells[0] } else { $null }
  $shellCreation = [long](Get-ObjectValue $linkedShell "processCreationFileTime" 0)
  $sidecarBinaryComplete = $sidecarBinaries.Count -eq 1 -and (Test-ExecutableEvidenceComplete $sidecarBinaries[0])
  $shellBinaryComplete = $shellBinaries.Count -eq 1 -and (Test-ExecutableEvidenceComplete $shellBinaries[0])
  $pass = (
    [bool](Get-ObjectValue $Listener "querySucceeded" $false) -and
    [bool](Get-ObjectValue $Listener "baseUrlLoopback" $false) -and
    [bool](Get-ObjectValue $Listener "addressContractPass" $false) -and
    $listenerPIDs.Count -eq 1 -and
    $listenerCreation -gt 0 -and
    [bool](Get-ObjectValue $Sidecar "querySucceeded" $false) -and
    $sidecarProcesses.Count -eq 1 -and
    $linkedSidecars.Count -eq 1 -and
    $sidecarCreation -eq $listenerCreation -and
    $sidecarBinaryComplete -and
    [bool](Get-ObjectValue $DesktopShell "querySucceeded" $false) -and
    $shellProcesses.Count -eq 1 -and
    $linkedShells.Count -eq 1 -and
    $shellCreation -gt 0 -and
    $shellBinaryComplete
  )
  $reasonCode = if (-not [bool](Get-ObjectValue $Listener "baseUrlLoopback" $false)) {
    "base-url-not-loopback"
  } elseif (-not [bool](Get-ObjectValue $Listener "addressContractPass" $false)) {
    "listener-address-contract-failed"
  } elseif (-not [bool](Get-ObjectValue $Listener "querySucceeded" $false)) {
    "listener-query-failed"
  } elseif ($listenerPIDs.Count -ne 1) {
    "listener-owner-ambiguous"
  } elseif ($listenerCreation -le 0) {
    "listener-creation-missing"
  } elseif ($sidecarProcesses.Count -ne 1 -or $linkedSidecars.Count -ne 1) {
    "sidecar-role-ambiguous"
  } elseif ($sidecarCreation -ne $listenerCreation) {
    "listener-sidecar-creation-mismatch"
  } elseif (-not $sidecarBinaryComplete) {
    "sidecar-binary-incomplete"
  } elseif ($shellProcesses.Count -ne 1 -or $linkedShells.Count -ne 1) {
    "shell-parent-mismatch"
  } elseif ($shellCreation -le 0) {
    "shell-creation-missing"
  } elseif (-not $shellBinaryComplete) {
    "shell-binary-incomplete"
  } else {
    "ready"
  }
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    listenerProcessId = $listenerPID
    listenerProcessCreationFileTime = $listenerCreation
    sidecarProcessId = [int](Get-ObjectValue $linkedSidecar "processId" 0)
    sidecarProcessCreationFileTime = $sidecarCreation
    sidecarParentProcessId = $parentPID
    shellProcessId = [int](Get-ObjectValue $linkedShell "processId" 0)
    shellProcessCreationFileTime = $shellCreation
    listenerOwnerCount = $listenerPIDs.Count
    sidecarProcessCount = $sidecarProcesses.Count
    sidecarBinaryCount = $sidecarBinaries.Count
    shellProcessCount = $shellProcesses.Count
    shellBinaryCount = $shellBinaries.Count
    sidecarBinaryComplete = $sidecarBinaryComplete
    shellBinaryComplete = $shellBinaryComplete
  }
}

function Get-CaatvRuntimeLinkSnapshot {
  $listener = Get-BaseUrlListenerEvidence
  $sidecar = Get-ProcessExecutableEvidence "sidecar" "^caatv-server(?:-[^.]+)?\.exe$"
  $desktopShell = Get-ProcessExecutableEvidence "desktop-shell" "^caatv-desktop-shell\.exe$"
  $contract = Test-RuntimeLinkContract $listener $sidecar $desktopShell
  return [pscustomobject][ordered]@{
    capturedAt = (Get-Date).ToUniversalTime().ToString("o")
    listener = $listener
    sidecar = $sidecar
    desktopShell = $desktopShell
    contract = $contract
  }
}

function Test-RuntimeLinkStability {
  param(
    [object]$First,
    [object]$Second
  )
  $firstContract = Get-ObjectValue $First "contract"
  $secondContract = Get-ObjectValue $Second "contract"
  $firstSidecarBinary = @((Get-ObjectValue (Get-ObjectValue $First "sidecar") "binaries" @()))
  $secondSidecarBinary = @((Get-ObjectValue (Get-ObjectValue $Second "sidecar") "binaries" @()))
  $firstShellBinary = @((Get-ObjectValue (Get-ObjectValue $First "desktopShell") "binaries" @()))
  $secondShellBinary = @((Get-ObjectValue (Get-ObjectValue $Second "desktopShell") "binaries" @()))
  $listenerPID = [int](Get-ObjectValue $firstContract "listenerProcessId" 0)
  $listenerCreation = [long](Get-ObjectValue $firstContract "listenerProcessCreationFileTime" 0)
  $sidecarPID = [int](Get-ObjectValue $firstContract "sidecarProcessId" 0)
  $sidecarCreation = [long](Get-ObjectValue $firstContract "sidecarProcessCreationFileTime" 0)
  $shellPID = [int](Get-ObjectValue $firstContract "shellProcessId" 0)
  $shellCreation = [long](Get-ObjectValue $firstContract "shellProcessCreationFileTime" 0)
  $processesStable = (
    $listenerPID -gt 0 -and $listenerCreation -gt 0 -and
    $listenerPID -eq [int](Get-ObjectValue $secondContract "listenerProcessId" 0) -and
    $listenerCreation -eq [long](Get-ObjectValue $secondContract "listenerProcessCreationFileTime" 0) -and
    $sidecarPID -gt 0 -and $sidecarCreation -gt 0 -and
    $sidecarPID -eq [int](Get-ObjectValue $secondContract "sidecarProcessId" 0) -and
    $sidecarCreation -eq [long](Get-ObjectValue $secondContract "sidecarProcessCreationFileTime" 0) -and
    $shellPID -gt 0 -and $shellCreation -gt 0 -and
    $shellPID -eq [int](Get-ObjectValue $secondContract "shellProcessId" 0) -and
    $shellCreation -eq [long](Get-ObjectValue $secondContract "shellProcessCreationFileTime" 0)
  )
  $binaryIdentityStable = (
    $firstSidecarBinary.Count -eq 1 -and $secondSidecarBinary.Count -eq 1 -and
    $firstShellBinary.Count -eq 1 -and $secondShellBinary.Count -eq 1 -and
    [string]::Equals((Get-CanonicalPath (Get-ObjectValue $firstSidecarBinary[0] "path" "")), (Get-CanonicalPath (Get-ObjectValue $secondSidecarBinary[0] "path" "")), [StringComparison]::OrdinalIgnoreCase) -and
    [string](Get-ObjectValue $firstSidecarBinary[0] "sha256" "") -eq [string](Get-ObjectValue $secondSidecarBinary[0] "sha256" "") -and
    [string]::Equals((Get-CanonicalPath (Get-ObjectValue $firstShellBinary[0] "path" "")), (Get-CanonicalPath (Get-ObjectValue $secondShellBinary[0] "path" "")), [StringComparison]::OrdinalIgnoreCase) -and
    [string](Get-ObjectValue $firstShellBinary[0] "sha256" "") -eq [string](Get-ObjectValue $secondShellBinary[0] "sha256" "")
  )
  $pass = [bool](Get-ObjectValue $firstContract "pass" $false) -and [bool](Get-ObjectValue $secondContract "pass" $false) -and $processesStable -and $binaryIdentityStable
  $reasonCode = if (-not [bool](Get-ObjectValue $firstContract "pass" $false)) {
    "first-snapshot-invalid"
  } elseif (-not [bool](Get-ObjectValue $secondContract "pass" $false)) {
    "second-snapshot-invalid"
  } elseif (-not $processesStable) {
    "process-identity-changed"
  } elseif (-not $binaryIdentityStable) {
    "binary-identity-changed"
  } else {
    "ready"
  }
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    listenerProcessId = $listenerPID
    listenerProcessCreationFileTime = $listenerCreation
    sidecarProcessId = $sidecarPID
    sidecarProcessCreationFileTime = $sidecarCreation
    shellProcessId = $shellPID
    shellProcessCreationFileTime = $shellCreation
    processesStable = $processesStable
    binaryIdentityStable = $binaryIdentityStable
  }
}

function Get-CaatvRuntimeLinkEvidence {
  $first = Get-CaatvRuntimeLinkSnapshot
  Start-Sleep -Milliseconds 150
  $second = Get-CaatvRuntimeLinkSnapshot
  $stability = Test-RuntimeLinkStability $first $second
  $contract = Get-ObjectValue $second "contract"
  $pass = [bool](Get-ObjectValue $contract "pass" $false) -and [bool](Get-ObjectValue $stability "pass" $false)
  return [pscustomobject][ordered]@{
    pass = $pass
    stable = [bool](Get-ObjectValue $stability "pass" $false)
    reasonCode = if ($pass) { "ready" } elseif (-not [bool](Get-ObjectValue $contract "pass" $false)) { [string](Get-ObjectValue $contract "reasonCode" "") } else { [string](Get-ObjectValue $stability "reasonCode" "") }
    listener = Get-ObjectValue $second "listener"
    sidecar = Get-ObjectValue $second "sidecar"
    desktopShell = Get-ObjectValue $second "desktopShell"
    contract = $contract
    snapshots = @($first, $second)
    stability = $stability
  }
}

function Get-InstallerEvidence {
  if ([string]::IsNullOrWhiteSpace($InstallerPath)) {
    return [pscustomobject][ordered]@{
      provided = $false
      pathArgument = ""
      isExe = $false
      binary = $null
    }
  }
  $binary = Get-ExecutableFileEvidence "installer" $InstallerPath
  $resolvedPath = [string](Get-ObjectValue $binary "path" $InstallerPath)
  return [pscustomobject][ordered]@{
    provided = $true
    pathArgument = $InstallerPath
    isExe = [IO.Path]::GetExtension($resolvedPath).Equals(".exe", [StringComparison]::OrdinalIgnoreCase)
    binary = $binary
  }
}

function Get-UninstallExecutablePath {
  param([AllowNull()][object]$Command)
  $text = ([string]$Command).Trim()
  if ([string]::IsNullOrWhiteSpace($text)) {
    return ""
  }
  $match = [Regex]::Match($text, '^\s*"([^"]+\.exe)"|^\s*(.+?\.exe)(?:\s|$)', [Text.RegularExpressions.RegexOptions]::IgnoreCase)
  if (-not $match.Success) {
    return ""
  }
  if ($match.Groups[1].Success) {
    return [string]$match.Groups[1].Value
  }
  return ([string]$match.Groups[2].Value).Trim()
}

function Test-PathInsideDirectory {
  param(
    [AllowNull()][object]$Path,
    [AllowNull()][object]$Directory
  )
  $pathValue = ([string]$Path).Trim()
  $directoryValue = ([string]$Directory).Trim()
  if ([string]::IsNullOrWhiteSpace($pathValue) -or [string]::IsNullOrWhiteSpace($directoryValue)) {
    return $false
  }
  try {
    $resolvedPath = (Resolve-Path -LiteralPath $pathValue -ErrorAction Stop).Path.TrimEnd('\')
    $resolvedDirectory = (Resolve-Path -LiteralPath $directoryValue -ErrorAction Stop).Path.TrimEnd('\') + '\'
    return $resolvedPath.StartsWith($resolvedDirectory, [StringComparison]::OrdinalIgnoreCase)
  } catch {
    return $false
  }
}

function Test-NsisInstallContract {
  param([object]$Evidence)
  $registryQueries = @((Get-ObjectValue $Evidence "registryQueries" @()))
  $expectedRegistryQueries = @(
    [pscustomobject]@{ name = "HKCU-current-user"; path = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall" },
    [pscustomobject]@{ name = "HKLM-64"; path = "HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall" },
    [pscustomobject]@{ name = "HKLM-32"; path = "HKLM:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall" }
  )
  $failedRegistryQueries = @($registryQueries | Where-Object { -not [bool](Get-ObjectValue $_ "querySucceeded" $false) })
  $querySetMatches = $true
  foreach ($expectedQuery in $expectedRegistryQueries) {
    $queryMatches = @($registryQueries | Where-Object {
      [string](Get-ObjectValue $_ "name" "") -eq [string](Get-ObjectValue $expectedQuery "name" "") -and
      [string]::Equals(([string](Get-ObjectValue $_ "path" "")).TrimEnd('\'), ([string](Get-ObjectValue $expectedQuery "path" "")).TrimEnd('\'), [StringComparison]::OrdinalIgnoreCase)
    })
    if ($queryMatches.Count -ne 1) {
      $querySetMatches = $false
    }
  }
  $uniqueQueryKeys = @($registryQueries | ForEach-Object {
    (([string](Get-ObjectValue $_ "name" "")).ToLowerInvariant() + "|" + ([string](Get-ObjectValue $_ "path" "")).TrimEnd('\').ToLowerInvariant())
  } | Sort-Object -Unique)
  $registryQuerySetExact = $registryQueries.Count -eq 3 -and $uniqueQueryKeys.Count -eq 3 -and $querySetMatches
  $registryQueriesComplete = $registryQuerySetExact -and $failedRegistryQueries.Count -eq 0
  $queryMatchTotal = [int](($registryQueries | Measure-Object -Property matchCount -Sum).Sum)
  $evidenceMatches = @((Get-ObjectValue $Evidence "matches" @()))
  $matchedQueries = @($registryQueries | Where-Object { [int](Get-ObjectValue $_ "matchCount" 0) -gt 0 })
  $matchViewBindingExact = (
    $evidenceMatches.Count -eq 1 -and
    $matchedQueries.Count -eq 1 -and
    [string](Get-ObjectValue $evidenceMatches[0] "registryViewName" "") -eq [string](Get-ObjectValue $matchedQueries[0] "name" "") -and
    [string]::Equals(([string](Get-ObjectValue $evidenceMatches[0] "registryViewPath" "")).TrimEnd('\'), ([string](Get-ObjectValue $matchedQueries[0] "path" "")).TrimEnd('\'), [StringComparison]::OrdinalIgnoreCase)
  )
  $pass = (
    $registryQueriesComplete -and
    [int](Get-ObjectValue $Evidence "matchCount" 0) -eq 1 -and
    $queryMatchTotal -eq 1 -and
    $matchViewBindingExact -and
    [bool](Get-ObjectValue $Evidence "displayNameMatches" $false) -and
    [bool](Get-ObjectValue $Evidence "installLocationFound" $false) -and
    [bool](Get-ObjectValue $Evidence "shellInsideInstallLocation" $false) -and
    [bool](Get-ObjectValue $Evidence "uninstallExecutableFound" $false) -and
    [bool](Get-ObjectValue $Evidence "uninstallInsideInstallLocation" $false) -and
    [bool](Get-ObjectValue $Evidence "uninstallNameMatches" $false)
  )
  $reasonCode = if (-not $registryQuerySetExact) {
    "registry-query-set-mismatch"
  } elseif ($failedRegistryQueries.Count -gt 0) {
    "registry-query-failed"
  } elseif ([int](Get-ObjectValue $Evidence "matchCount" 0) -ne 1 -or $queryMatchTotal -ne 1) {
    "uninstall-registration-ambiguous"
  } elseif (-not $matchViewBindingExact) {
    "uninstall-registration-view-mismatch"
  } elseif (-not [bool](Get-ObjectValue $Evidence "displayNameMatches" $false)) {
    "display-name-mismatch"
  } elseif (-not [bool](Get-ObjectValue $Evidence "installLocationFound" $false)) {
    "install-location-missing"
  } elseif (-not [bool](Get-ObjectValue $Evidence "shellInsideInstallLocation" $false)) {
    "shell-outside-install-location"
  } elseif (-not [bool](Get-ObjectValue $Evidence "uninstallExecutableFound" $false)) {
    "uninstaller-missing"
  } elseif (-not [bool](Get-ObjectValue $Evidence "uninstallInsideInstallLocation" $false)) {
    "uninstaller-outside-install-location"
  } elseif (-not [bool](Get-ObjectValue $Evidence "uninstallNameMatches" $false)) {
    "uninstaller-name-mismatch"
  } else {
    "ready"
  }
  return [pscustomobject][ordered]@{
    pass = $pass
    reasonCode = $reasonCode
    registryQueriesComplete = $registryQueriesComplete
    registryQuerySetExact = $registryQuerySetExact
    registryQueriesUnique = $uniqueQueryKeys.Count -eq $registryQueries.Count
    queryMatchTotal = $queryMatchTotal
    matchViewBindingExact = $matchViewBindingExact
    failedRegistryQueryCount = $failedRegistryQueries.Count
    uninstallInsideInstallLocation = [bool](Get-ObjectValue $Evidence "uninstallInsideInstallLocation" $false)
    uninstallNameMatches = [bool](Get-ObjectValue $Evidence "uninstallNameMatches" $false)
  }
}

function Get-NsisInstallEvidence {
  param([object]$RuntimeLink)
  $contract = Get-ObjectValue $RuntimeLink "contract"
  $shellProcessID = [int](Get-ObjectValue $contract "shellProcessId" 0)
  $desktopShell = Get-ObjectValue $RuntimeLink "desktopShell"
  $shellBinaries = @((Get-ObjectValue $desktopShell "binaries" @()))
  $shellBinary = if ($shellBinaries.Count -eq 1) { $shellBinaries[0] } else { $null }
  $shellPath = [string](Get-ObjectValue $shellBinary "path" "")
  $registryViews = @(
    [pscustomobject][ordered]@{ name = "HKCU-current-user"; path = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall" },
    [pscustomobject][ordered]@{ name = "HKLM-64"; path = "HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall" },
    [pscustomobject][ordered]@{ name = "HKLM-32"; path = "HKLM:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall" }
  )
  $entries = @()
  $registryQueries = @()
  foreach ($registryView in $registryViews) {
    $registryPath = [string](Get-ObjectValue $registryView "path" "")
    $viewEntries = @()
    $pathExists = $false
    $querySucceeded = $false
    $queryError = ""
    try {
      $pathExists = Test-Path -LiteralPath $registryPath -PathType Container -ErrorAction Stop
      if ($pathExists) {
        $viewEntries = @(
          Get-ItemProperty -Path (Join-Path $registryPath "*") -ErrorAction Stop |
          Where-Object { ([string](Get-ObjectValue $_ "DisplayName" "")).Trim() -eq "CAATV Desktop" } |
          ForEach-Object {
            [pscustomobject][ordered]@{
              registryViewName = [string](Get-ObjectValue $registryView "name" "")
              registryViewPath = $registryPath
              registryPath = [string](Get-ObjectValue $_ "PSPath" "")
              displayName = [string](Get-ObjectValue $_ "DisplayName" "")
              displayVersion = [string](Get-ObjectValue $_ "DisplayVersion" "")
              publisher = [string](Get-ObjectValue $_ "Publisher" "")
              installLocation = [string](Get-ObjectValue $_ "InstallLocation" "")
              displayIcon = [string](Get-ObjectValue $_ "DisplayIcon" "")
              uninstallString = [string](Get-ObjectValue $_ "UninstallString" "")
              quietUninstallString = [string](Get-ObjectValue $_ "QuietUninstallString" "")
            }
          }
        )
      }
      $querySucceeded = $true
    } catch {
      $queryError = [string]$_.Exception.Message
    }
    $entries += $viewEntries
    $registryQueries += [pscustomobject][ordered]@{
      name = [string](Get-ObjectValue $registryView "name" "")
      path = $registryPath
      pathExists = $pathExists
      querySucceeded = $querySucceeded
      matchCount = $viewEntries.Count
      error = $queryError
    }
  }
  $entry = if ($entries.Count -eq 1) { $entries[0] } else { $null }
  $installLocation = [string](Get-ObjectValue $entry "installLocation" "")
  $uninstallCommand = [string](Get-ObjectValue $entry "uninstallString" "")
  if ([string]::IsNullOrWhiteSpace($uninstallCommand)) {
    $uninstallCommand = [string](Get-ObjectValue $entry "quietUninstallString" "")
  }
  $uninstallPath = Get-UninstallExecutablePath $uninstallCommand
  $installLocationFound = -not [string]::IsNullOrWhiteSpace($installLocation) -and (Test-Path -LiteralPath $installLocation -PathType Container)
  $uninstallFound = -not [string]::IsNullOrWhiteSpace($uninstallPath) -and (Test-Path -LiteralPath $uninstallPath -PathType Leaf)
  $shellInside = $shellProcessID -gt 0 -and (Test-PathInsideDirectory $shellPath $installLocation)
  $uninstallInside = $uninstallFound -and (Test-PathInsideDirectory $uninstallPath $installLocation)
  $uninstallNameMatches = $uninstallFound -and [IO.Path]::GetFileName($uninstallPath).Equals("uninstall.exe", [StringComparison]::OrdinalIgnoreCase)
  $evidence = [pscustomobject][ordered]@{
    expectedDisplayName = "CAATV Desktop"
    shellProcessId = $shellProcessID
    shellPath = $shellPath
    registryPaths = @($registryViews | ForEach-Object { [string](Get-ObjectValue $_ "path" "") })
    registryQueries = $registryQueries
    matchCount = $entries.Count
    matches = $entries
    displayNameMatches = ([string](Get-ObjectValue $entry "displayName" "")) -eq "CAATV Desktop"
    installLocation = $installLocation
    installLocationFound = $installLocationFound
    shellInsideInstallLocation = $shellInside
    uninstallExecutable = $uninstallPath
    uninstallExecutableFound = $uninstallFound
    uninstallInsideInstallLocation = $uninstallInside
    uninstallNameMatches = $uninstallNameMatches
  }
  $assessment = Test-NsisInstallContract $evidence
  return [pscustomobject][ordered]@{
    pass = [bool](Get-ObjectValue $assessment "pass" $false)
    reasonCode = [string](Get-ObjectValue $assessment "reasonCode" "")
    evidence = $evidence
    assessment = $assessment
  }
}

function Add-ProcessProvenanceResult {
  param(
    [string]$Id,
    [string]$Label,
    [object]$Evidence,
    [bool]$Required
  )
  $querySucceeded = [bool](Get-ObjectValue $Evidence "querySucceeded" $false)
  $processCount = [int](Get-ObjectValue $Evidence "processCount" 0)
  $binaries = @((Get-ObjectValue $Evidence "binaries" @()))
  $complete = @($binaries | Where-Object {
    [bool](Get-ObjectValue $_ "found" $false) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "version" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "sha256" ""))
  })
  $incomplete = @($binaries | Where-Object {
    -not [bool](Get-ObjectValue $_ "found" $false) -or
    [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "version" "")) -or
    [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "sha256" ""))
  })
  if (-not $querySucceeded) {
    $status = if ($Required) { "FAIL" } else { "SKIP" }
    Add-Result $Id $status "$Label process provenance could not be queried" $Evidence
  } elseif ($binaries.Count -eq 0) {
    $status = if ($Required) { "FAIL" } else { "SKIP" }
    Add-Result $Id $status "$Label process was not found; executable, version, and SHA256 provenance are unavailable" $Evidence
  } elseif ($processCount -ne 1 -or $binaries.Count -ne 1) {
    Add-Result $Id "FAIL" "$Label role is ambiguous; strict provenance requires exactly one process and one executable identity" $Evidence
  } elseif ($complete.Count -eq 0) {
    $status = if ($Required) { "FAIL" } else { "WARN" }
    Add-Result $Id $status "$Label executable provenance is incomplete; path, version, and SHA256 are all required for a complete record" $Evidence
  } elseif ($incomplete.Count -gt 0) {
    $status = if ($Required) { "FAIL" } else { "WARN" }
    Add-Result $Id $status "Some $Label executable provenance entries are incomplete" $Evidence
  } else {
    Add-Result $Id "PASS" "Captured $Label executable path, version, and SHA256" $Evidence
  }
}

function Add-RuntimeLinkProvenanceResult {
  param([object]$Evidence)
  $contract = Get-ObjectValue $Evidence "contract"
  if ([bool](Get-ObjectValue $Evidence "pass" $false) -and [bool](Get-ObjectValue $contract "pass" $false) -and [bool](Get-ObjectValue $Evidence "stable" $false)) {
    Add-Result "provenance.runtime-link" "PASS" "Two stable loopback listener snapshots bind the same creation-time sidecar identity to the same desktop shell parent" $Evidence
    return
  }
  $strict = [bool]$RequireProvenance -or [bool]$RequireNsisInstall -or [bool]$UseLocalBrowserReceiverFallback
  $status = if ($strict) { "FAIL" } else { "WARN" }
  Add-Result "provenance.runtime-link" $status "BaseUrl listener, sidecar, and desktop shell parent-child provenance is incomplete or ambiguous" $Evidence
}

function Add-NsisInstallProvenanceResult {
  param([object]$Evidence)
  if ([bool](Get-ObjectValue $Evidence "pass" $false)) {
    Add-Result "provenance.nsis-install" "PASS" "The running desktop shell is inside the uniquely registered NSIS install and has a real uninstaller" $Evidence
    return
  }
  $status = if ($RequireNsisInstall) { "FAIL" } else { "SKIP" }
  Add-Result "provenance.nsis-install" $status "A unique real NSIS installation, installed shell path, and uninstall registration were not proven" $Evidence
}

function Add-InstallerProvenanceResult {
  param([object]$Evidence)
  $provided = [bool](Get-ObjectValue $Evidence "provided" $false)
  $binary = Get-ObjectValue $Evidence "binary"
  $found = [bool](Get-ObjectValue $binary "found" $false)
  $sha256 = [string](Get-ObjectValue $binary "sha256" "")
  $isExe = [bool](Get-ObjectValue $Evidence "isExe" $false)
  if (-not $provided) {
    $status = if ($RequireNsisInstall) { "FAIL" } else { "SKIP" }
    Add-Result "provenance.installer" $status "InstallerPath was not supplied; NSIS installer SHA256 provenance was not captured" $Evidence
  } elseif (-not $found -or [string]::IsNullOrWhiteSpace($sha256)) {
    $status = if ($RequireNsisInstall) { "FAIL" } else { "SKIP" }
    Add-Result "provenance.installer" $status "InstallerPath could not provide a readable installer SHA256" $Evidence
  } elseif (-not $isExe) {
    $status = if ($RequireNsisInstall) { "FAIL" } else { "WARN" }
    Add-Result "provenance.installer" $status "InstallerPath is hashed but is not an .exe NSIS installer candidate" $Evidence
  } else {
    Add-Result "provenance.installer" "PASS" "Captured the installer executable and SHA256" $Evidence
  }
}

function Get-BrowserBinaryEvidence {
  $evidence = @()
  foreach ($browser in $script:InstalledBrowsers) {
    $path = [string](Get-ObjectValue $browser "path" "")
    $fileVersion = ""
    $productVersion = ""
    $sha256 = ""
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
      $sha256 = [string](Get-ObjectValue (Get-FileHash -LiteralPath $path -Algorithm SHA256 -ErrorAction Stop) "Hash" "")
      if ($sha256 -notmatch '^[A-Fa-f0-9]{64}$') {
        throw "Browser executable has no valid SHA256"
      }
    } catch {
      $errorMessage = [string]$_.Exception.Message
    }
    $evidence += [pscustomobject][ordered]@{
      name = Get-ObjectValue $browser "name" ""
      path = $path
      fileVersion = $fileVersion
      productVersion = $productVersion
      sha256 = $sha256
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
  $runtimeLink = Get-CaatvRuntimeLinkEvidence
  $desktopShell = Get-ObjectValue $runtimeLink "desktopShell"
  $sidecar = Get-ObjectValue $runtimeLink "sidecar"
  $installer = Get-InstallerEvidence
  $nsisInstall = Get-NsisInstallEvidence $runtimeLink
  $script:RuntimeLinkEvidence = $runtimeLink
  $script:NsisInstallEvidence = $nsisInstall
  $script:ProvenanceStart = [pscustomobject][ordered]@{
    capturedAt = (Get-Date).ToString("o")
    windowsBuild = $windowsBuild
    acceptanceScript = $acceptanceScript
    browserBinaries = $browserBinaries
    desktopShell = $desktopShell
    sidecar = $sidecar
    runtimeLink = $runtimeLink
    installer = $installer
    nsisInstall = $nsisInstall
  }

  $windowsBuildContract = Test-WindowsBuildContract $windowsBuild
  if ([bool](Get-ObjectValue $windowsBuildContract "pass" $false)) {
    Add-Result "provenance.windows" "PASS" "Captured Windows product, edition, display version, build, and UBR before acceptance actions" @{ evidence = $windowsBuild; contract = $windowsBuildContract }
  } else {
    $status = if ($RequireProvenance -or $RequireNsisInstall) { "FAIL" } else { "WARN" }
    Add-Result "provenance.windows" $status "Windows build provenance is missing product, edition, display version, build, or UBR" @{ evidence = $windowsBuild; contract = $windowsBuildContract }
  }

  $startHash = [string](Get-ObjectValue $acceptanceScript "sha256" "")
  $startHashError = [string](Get-ObjectValue $acceptanceScript "error" "")
  if (-not [string]::IsNullOrWhiteSpace($startHash) -and [string]::IsNullOrWhiteSpace($startHashError)) {
    Add-Result "provenance.script-start" "PASS" "Captured the acceptance script SHA256 before acceptance actions" $acceptanceScript
  } else {
    Add-Result "provenance.script-start" "FAIL" "The acceptance script SHA256 could not be captured before acceptance actions" $acceptanceScript
  }

  Add-ProcessProvenanceResult "provenance.desktop-shell" "Desktop shell" $desktopShell ([bool]$RequireProvenance)
  Add-ProcessProvenanceResult "provenance.sidecar" "Sidecar" $sidecar ([bool]$RequireProvenance)
  Add-RuntimeLinkProvenanceResult $runtimeLink
  Add-InstallerProvenanceResult $installer
  Add-NsisInstallProvenanceResult $nsisInstall

  $invalidBrowserEvidence = @($browserBinaries | Where-Object {
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "error" "")) -or
    [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "path" "")) -or
    [string](Get-ObjectValue $_ "sha256" "") -notmatch '^[A-Fa-f0-9]{64}$' -or
    (
      [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "fileVersion" "")) -and
      [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "productVersion" ""))
    )
  })
  $usableBrowserEvidence = @($browserBinaries | Where-Object {
    [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "error" "")) -and
    -not [string]::IsNullOrWhiteSpace([string](Get-ObjectValue $_ "path" "")) -and
    [string](Get-ObjectValue $_ "sha256" "") -match '^[A-Fa-f0-9]{64}$' -and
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
  $browserStrictlyRequired = -not $SkipPage -or (-not $SkipMedia -and $ExpectedMediaReceiver -eq "browser")
  $browserMayBeRequired = $browserStrictlyRequired -or (-not $SkipMedia -and $ExpectedMediaReceiver -eq "auto" -and -not $RequireTauriHidden)
  $specificBrowserRequired = $ExpectedBrowser -ne "auto" -and $browserStrictlyRequired
  if ($browserBinaries.Count -eq 0) {
    if ($browserStrictlyRequired -or $specificBrowserRequired) {
      Add-Result "provenance.browser" "FAIL" "No required browser binary was available for path, version, and SHA256 provenance"
    } elseif ($browserMayBeRequired) {
      Add-Result "provenance.browser" "WARN" "No browser binary path, version, and SHA256 provenance is available; this media-only run must use Tauri to be complete"
    } else {
      Add-Result "provenance.browser" "PASS" "Browser binary provenance is not required for this strict Tauri-only run"
    }
  } elseif ($specificBrowserRequired -and $expectedEvidence.Count -eq 0) {
    Add-Result "provenance.browser" "FAIL" "The expected browser does not have complete path, version, and SHA256 provenance" @{ expectedBrowser = $ExpectedBrowser; evidence = $browserBinaries }
  } elseif ($usableBrowserEvidence.Count -eq 0 -and $browserMayBeRequired) {
    Add-Result "provenance.browser" "FAIL" "No potentially required browser has complete path, version, and SHA256 provenance" $browserBinaries
  } elseif ($invalidBrowserEvidence.Count -gt 0) {
    Add-Result "provenance.browser" "WARN" "Some detected browser binaries have incomplete path, version, or SHA256 provenance" @{ usable = $usableBrowserEvidence; invalid = $invalidBrowserEvidence }
  } else {
    Add-Result "provenance.browser" "PASS" "Captured browser binary paths, versions, and SHA256 values before acceptance actions" $browserBinaries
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
    kind = "caatv-windows-cast-acceptance-v2"
    schemaVersion = 2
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
    expectedMediaReceiver = $ExpectedMediaReceiver
    expectedMediaType = $ExpectedMediaType
    resolvedMediaType = $script:ResolvedMediaType
    mediaReceiverContract = $script:MediaReceiverContract
    mediaPlaybackContract = $script:MediaPlaybackContract
    mediaAudioTelemetry = $script:MediaAudioTelemetry
    installedBrowsers = $script:InstalledBrowsers
    browserBinaries = Get-ObjectValue $script:ProvenanceStart "browserBinaries" @()
    desktopShell = Get-ObjectValue $script:ProvenanceStart "desktopShell"
    sidecar = Get-ObjectValue $script:ProvenanceStart "sidecar"
    runtimeLink = Get-ObjectValue $script:ProvenanceStart "runtimeLink"
    installer = Get-ObjectValue $script:ProvenanceStart "installer"
    nsisInstall = Get-ObjectValue $script:ProvenanceStart "nsisInstall"
    installerPath = $InstallerPath
    displays = $script:Displays
    selectedStartDisplay = $script:SelectedStartDisplay
    selectedHandoffDisplay = $script:SelectedHandoffDisplay
    nonInteractive = [bool]$NonInteractive
    skipMedia = [bool]$SkipMedia
    skipPage = [bool]$SkipPage
    requireTauriHidden = [bool]$RequireTauriHidden
    requireTauriTrayHidden = [bool]$RequireTauriTrayHidden
    requireNegativeCoordinates = [bool]$RequireNegativeCoordinates
    requireProvenance = [bool]$RequireProvenance
    requireNsisInstall = [bool]$RequireNsisInstall
    useLocalBrowserReceiverFallback = [bool]$UseLocalBrowserReceiverFallback
    browserReceiverFallback = $script:BrowserReceiverFallback
    exitCleanupOnly = [bool]$ExitCleanupOnly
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

if ($ProbeMediaTimelineGate -or $ProbeMediaContracts -or $ProbeWindowsContracts) {
  $probeExitCode = 0
  if ($ProbeMediaTimelineGate) {
    $probeExitCode = [Math]::Max($probeExitCode, (Invoke-MediaTimelineGateProbe))
  }
  if ($ProbeMediaContracts) {
    $probeExitCode = [Math]::Max($probeExitCode, (Invoke-MediaContractProbe))
  }
  if ($ProbeWindowsContracts) {
    $probeExitCode = [Math]::Max($probeExitCode, (Invoke-WindowsAcceptanceContractProbe))
  }
  exit $probeExitCode
}

if ($ExitCleanupOnly) {
  $SkipMedia = $true
  $SkipPage = $true
  try {
    Invoke-ExitCleanupAcceptance
  } catch {
    $script:FatalError = [string]$_.Exception.Message
    Add-Result "fatal" "FAIL" "Exit cleanup acceptance aborted: $($script:FatalError)"
  } finally {
    try {
      Complete-AcceptanceProvenance
    } catch {
      Add-Result "provenance.script-integrity" "FAIL" "Script integrity verification aborted unexpectedly" ([string]$_.Exception.Message)
    }
  }
  exit (Write-Report)
}

try {
  if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw "This acceptance script must run on a real Windows desktop"
  }
  $baseURI = New-Object Uri($BaseUrl)
  if (-not $baseURI.IsAbsoluteUri -or -not $baseURI.IsLoopback -or $baseURI.Port -le 0) {
    throw "BaseUrl must be an absolute loopback URL with an explicit TCP port"
  }
  if ($SkipMedia -and $SkipPage) {
    throw "SkipMedia and SkipPage cannot both be set"
  }
  if ($RequireTauriHidden -and $ExpectedMediaReceiver -eq "browser") {
    throw "ExpectedMediaReceiver=browser conflicts with RequireTauriHidden"
  }
  if ($UseLocalBrowserReceiverFallback) {
    $fallbackContract = Test-LocalBrowserReceiverFallbackContract `
      $BaseUrl `
      $ExpectedMediaReceiver `
      $ExpectedBrowser `
      ([bool]$RequireTauriHidden) `
      ([bool]$SkipMedia)
    if (-not [bool](Get-ObjectValue $fallbackContract "pass" $false)) {
      throw "UseLocalBrowserReceiverFallback is invalid: $(Get-ObjectValue $fallbackContract 'reasonCode' '')"
    }
  }
  $script:InstalledBrowsers = @(Find-InstalledChromiumBrowsers)

  Initialize-WindowInspector
  Write-Step "Read CAATV bootstrap from $BaseUrl"
  $script:Bootstrap = Invoke-CaatvJson "GET" "/api/bootstrap" $null 10
  $platform = ([string](Get-ObjectValue $script:Bootstrap "platform" "")).ToLowerInvariant()
  $executor = ([string](Get-ObjectValue $script:Bootstrap "executor" "")).ToLowerInvariant()
  if ($platform -ne "windows" -or $executor -ne "windows") {
    throw "CAATV must report platform=windows and executor=windows; got platform=$platform executor=$executor"
  }
  Add-Result "host.windows" "PASS" "CAATV is running with the Windows executor" @{ platform = $platform; executor = $executor }
  Initialize-AcceptanceProvenance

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
    $mediaBrowserRequired = -not $SkipMedia -and $ExpectedMediaReceiver -eq "browser"
    if (-not $SkipPage -or $mediaBrowserRequired) {
      throw "No supported Chromium browser was found in the standard Chrome/Edge/Brave/Chromium install paths required by this acceptance run"
    }
    if ($RequireTauriHidden -or $ExpectedMediaReceiver -eq "tauri") {
      Add-Result "browser.requirement" "PASS" "Chromium is not required because this run skips page acceptance and requires the Tauri media receiver"
    } else {
      Add-Result "browser.installed" "WARN" "No supported Chromium browser was found; this media-only run can continue only if Tauri becomes the receiver owner"
    }
  } else {
    Add-Result "browser.installed" "PASS" "Detected supported browser(s): $((@($script:InstalledBrowsers | ForEach-Object { $_.name })) -join ', ')" $script:InstalledBrowsers
  }
  $specificBrowserRequired = $ExpectedBrowser -ne "auto" -and (
    -not $SkipPage -or
    (-not $SkipMedia -and $ExpectedMediaReceiver -eq "browser")
  )
  if ($specificBrowserRequired -and -not @($script:InstalledBrowsers | Where-Object { $_.name -eq $ExpectedBrowser })) {
    Add-Result "browser.expected-installed" "FAIL" "Expected browser $ExpectedBrowser was not found in a standard install path" $script:InstalledBrowsers
  }

  Write-Step "Reset any active cast before the acceptance run"
  Stop-CastSafely | Out-Null
  Wait-CastInactive | Out-Null
  Invoke-NegativeAcceptance

  try {
    Invoke-MediaAcceptance
  } catch {
    Add-Result "media.unhandled" "FAIL" "Media acceptance phase aborted" ([string]$_.Exception.Message)
    Stop-CastSafely | Out-Null
  } finally {
    if ($UseLocalBrowserReceiverFallback) {
      Exit-LocalBrowserReceiverFallback
    }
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
    if (-not [string]::IsNullOrWhiteSpace($script:BrowserReceiverLeaseToken)) {
      Exit-LocalBrowserReceiverFallback -SuppressMissing -ResultId "final.browser-fallback.lease-release"
    }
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
