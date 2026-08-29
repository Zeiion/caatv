[CmdletBinding()]
param(
  [string]$BaseUrl = $(if ($env:CAATV_BASE_URL) { $env:CAATV_BASE_URL } else { "http://127.0.0.1:4545" }),
  [string]$LocalAddress = $(if ($env:CAATV_DLNA_INTERFACE) { $env:CAATV_DLNA_INTERFACE } else { "" }),
  [int]$Seconds = 120,
  [int]$PollSeconds = 1,
  [switch]$IncludeLocal
)

$ErrorActionPreference = "Stop"

function Write-Section {
  param([string]$Title)
  Write-Host ""
  Write-Host "== $Title =="
}

function Write-Check {
  param([string]$Name, [string]$Status, [string]$Detail = "")
  if ($Detail) {
    Write-Host ("[{0}] {1}: {2}" -f $Status, $Name, $Detail)
  } else {
    Write-Host ("[{0}] {1}" -f $Status, $Name)
  }
}

function Parse-Counts {
  param([string]$Text, [string]$Pattern, [string[]]$Names)
  $result = @{}
  foreach ($name in $Names) {
    $result[$name] = 0
  }
  $match = [regex]::Match($Text, $Pattern)
  if (-not $match.Success) {
    return $result
  }
  foreach ($name in $Names) {
    if ($match.Groups[$name].Success) {
      $result[$name] = [int]$match.Groups[$name].Value
    }
  }
  return $result
}

function Start-LoggedPowerShell {
  param(
    [string]$ScriptPath,
    [string[]]$Arguments,
    [string]$StdoutPath,
    [string]$StderrPath
  )
  $argList = @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", $ScriptPath) + $Arguments
  return Start-Process -FilePath powershell -ArgumentList $argList -WorkingDirectory (Get-Location).Path -WindowStyle Hidden -RedirectStandardOutput $StdoutPath -RedirectStandardError $StderrPath -PassThru
}

function Wait-LoggedProcess {
  param($Process, [int]$TimeoutMilliseconds)
  if (-not $Process.WaitForExit($TimeoutMilliseconds)) {
    try {
      $Process.Kill()
    } catch {
    }
    return $false
  }
  return $true
}

$scriptRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$sniffScript = Join-Path $scriptRoot "dlna-sniff.ps1"
$watchScript = Join-Path $scriptRoot "dlna-watch.ps1"
if (-not (Test-Path -LiteralPath $sniffScript)) {
  throw "missing $sniffScript"
}
if (-not (Test-Path -LiteralPath $watchScript)) {
  throw "missing $watchScript"
}

Write-Section "DLNA field test"
Write-Check "BaseUrl" "OK" $BaseUrl
Write-Check "Window" "OK" ("{0}s" -f $Seconds)
if ($LocalAddress) {
  Write-Check "LocalAddress" "OK" $LocalAddress
} else {
  Write-Check "LocalAddress" "INFO" "auto from CAATV compatibility endpoint"
}
Write-Host "Refresh the TV/control app cast list now. Keep it open until this command finishes."

$stamp = Get-Date -Format "yyyyMMdd-HHmmss"
$sniffOut = Join-Path $env:TEMP "caatv-dlna-field-sniff-$stamp.out.log"
$sniffErr = Join-Path $env:TEMP "caatv-dlna-field-sniff-$stamp.err.log"
$watchOut = Join-Path $env:TEMP "caatv-dlna-field-watch-$stamp.out.log"
$watchErr = Join-Path $env:TEMP "caatv-dlna-field-watch-$stamp.err.log"

$sniffArgs = @("-BaseUrl", $BaseUrl, "-Seconds", [string]$Seconds)
if ($LocalAddress) {
  $sniffArgs += @("-LocalAddress", $LocalAddress)
}
if ($IncludeLocal) {
  $sniffArgs += "-IncludeLocal"
}
$watchArgs = @("-BaseUrl", $BaseUrl, "-Seconds", [string]$Seconds, "-PollSeconds", [string]$PollSeconds, "-NoAnnounce")

$sniff = Start-LoggedPowerShell -ScriptPath $sniffScript -Arguments $sniffArgs -StdoutPath $sniffOut -StderrPath $sniffErr
$watch = Start-LoggedPowerShell -ScriptPath $watchScript -Arguments $watchArgs -StdoutPath $watchOut -StderrPath $watchErr
$timeout = [Math]::Max(15000, ($Seconds + 20) * 1000)
$sniffDone = Wait-LoggedProcess -Process $sniff -TimeoutMilliseconds $timeout
$watchDone = Wait-LoggedProcess -Process $watch -TimeoutMilliseconds $timeout
try {
  $sniff.Refresh()
} catch {
}
try {
  $watch.Refresh()
} catch {
}

$sniffText = ""
$watchText = ""
$sniffError = ""
$watchError = ""
if (Test-Path -LiteralPath $sniffOut) {
  $sniffText = Get-Content -LiteralPath $sniffOut -Raw -ErrorAction SilentlyContinue
}
if (Test-Path -LiteralPath $watchOut) {
  $watchText = Get-Content -LiteralPath $watchOut -Raw -ErrorAction SilentlyContinue
}
if (Test-Path -LiteralPath $sniffErr) {
  $sniffError = Get-Content -LiteralPath $sniffErr -Raw -ErrorAction SilentlyContinue
}
if (Test-Path -LiteralPath $watchErr) {
  $watchError = Get-Content -LiteralPath $watchErr -Raw -ErrorAction SilentlyContinue
}
if ($null -eq $sniffText) {
  $sniffText = ""
}
if ($null -eq $watchText) {
  $watchText = ""
}
if ($null -eq $sniffError) {
  $sniffError = ""
}
if ($null -eq $watchError) {
  $watchError = ""
}

Write-Section "Raw SSDP"
if (-not $sniffDone) {
  Write-Check "Sniff" "FAIL" "timed out"
} elseif ($null -ne $sniff.ExitCode -and $sniff.ExitCode -ne 0) {
  Write-Check "Sniff" "FAIL" ("exit={0}; {1}" -f $sniff.ExitCode, $sniffError.Trim())
} else {
  $sniffText.TrimEnd() | Write-Host
}

Write-Section "Server HTTP/watch"
if (-not $watchDone) {
  Write-Check "Watch" "FAIL" "timed out"
} elseif ($null -ne $watch.ExitCode -and $watch.ExitCode -ne 0) {
  Write-Check "Watch" "FAIL" ("exit={0}; {1}" -f $watch.ExitCode, $watchError.Trim())
} else {
  $watchText.TrimEnd() | Write-Host
}

$rawCounts = Parse-Counts $sniffText "\[.*?\]\s+Raw M-SEARCH:\s+DLNA=(?<DLNA>\d+);\s+ALL=(?<ALL>\d+);\s+DIAL=(?<DIAL>\d+);\s+OTHER=(?<OTHER>\d+)" @("DLNA", "ALL", "DIAL", "OTHER")
$serverCounts = Parse-Counts $sniffText "\[.*?\]\s+Server records:\s+DLNA=(?<DLNA>\d+);\s+ALL=(?<ALL>\d+);\s+DIAL=(?<DIAL>\d+);\s+OTHER=(?<OTHER>\d+)" @("DLNA", "ALL", "DIAL", "OTHER")
$serverResponseCounts = Parse-Counts $sniffText "\[.*?\]\s+Server response writes:\s+DLNA=(?<DLNA>\d+);\s+ALL=(?<ALL>\d+);\s+DIAL=(?<DIAL>\d+);\s+OTHER=(?<OTHER>\d+);\s+responses=(?<RESPONSES>\d+);\s+errors=(?<ERRORS>\d+)" @("DLNA", "ALL", "DIAL", "OTHER", "RESPONSES", "ERRORS")
$httpCounts = Parse-Counts $watchText "\[.*?\]\s+External HTTP:\s+DLNA=(?<DLNA>\d+);\s+DIAL=(?<DIAL>\d+)" @("DLNA", "DIAL")

$rawDLNA = $rawCounts["DLNA"] + $rawCounts["ALL"]
$rawDIAL = $rawCounts["DIAL"]
$rawOther = $rawCounts["OTHER"]
$serverDLNA = $serverCounts["DLNA"] + $serverCounts["ALL"]
$serverResponseWrites = $serverResponseCounts["RESPONSES"]
$serverResponseErrors = $serverResponseCounts["ERRORS"]
$httpDLNA = $httpCounts["DLNA"]

Write-Section "Decision"
Write-Check "Counts" "INFO" ("rawDLNAOrAll={0}; serverDLNAOrAll={1}; serverResponseWrites={2}; serverResponseErrors={3}; externalDLNAHTTP={4}; rawDIAL={5}; rawOTHER={6}; externalDIALHTTP={7}" -f $rawDLNA, $serverDLNA, $serverResponseWrites, $serverResponseErrors, $httpDLNA, $rawDIAL, $rawOther, $httpCounts["DIAL"])
if ($rawDLNA -eq 0) {
  if ($rawDIAL -gt 0) {
    Write-Check "Likely gap" "WARN" "only DIAL discovery reached this host; multicast is not completely blocked, but this control path is not sending DLNA MediaRenderer or ssdp:all searches. Use a DLNA/UPnP renderer-capable cast menu/app or enable the TV's DLNA renderer mode."
  } elseif ($rawOther -gt 0) {
    Write-Check "Likely gap" "WARN" "only non-DLNA SSDP reached this host; multicast is partially visible, but no MediaRenderer or ssdp:all discovery was sent by the TV/control app"
  } else {
    Write-Check "Likely gap" "WARN" "no raw DLNA MediaRenderer or ssdp:all M-SEARCH reached this host; check TV DLNA mode, AP isolation, VLAN, IGMP snooping, or multicast blocking"
  }
} elseif ($serverDLNA -eq 0) {
  Write-Check "Likely gap" "WARN" "raw DLNA/ssdp:all reached UDP 1900 but CAATV did not record it; check Windows firewall and UDP 1900 listener state"
} elseif ($serverResponseErrors -gt 0) {
  Write-Check "Likely gap" "WARN" "CAATV recorded DLNA/ssdp:all discovery but SSDP response writes reported errors; check firewall, NIC binding, and route selection"
} elseif ($serverResponseWrites -eq 0) {
  Write-Check "Likely gap" "WARN" "CAATV recorded DLNA/ssdp:all discovery but did not write any SSDP response; inspect the server record details above"
} elseif ($httpDLNA -eq 0) {
  Write-Check "Likely gap" "WARN" "CAATV recorded DLNA/ssdp:all discovery and wrote SSDP responses, but no external DLNA description/SOAP HTTP followed; the control point may not receive the response or may filter CAATV after SSDP"
} else {
  Write-Check "DLNA evidence" "OK" "external DLNA discovery and HTTP reached CAATV"
}

Write-Check "Logs" "INFO" ("sniff={0}; watch={1}" -f $sniffOut, $watchOut)
