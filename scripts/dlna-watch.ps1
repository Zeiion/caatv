[CmdletBinding()]
param(
  [string]$BaseUrl = $(if ($env:CAATV_BASE_URL) { $env:CAATV_BASE_URL } else { "http://127.0.0.1:4545" }),
  [int]$Seconds = 120,
  [int]$PollSeconds = 2,
  [int]$AnnounceEverySeconds = 30,
  [switch]$NoAnnounce,
  [switch]$IncludeHistory,
  [switch]$RequireDLNA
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

function Get-IntOrZero {
  param($Value)
  if ($null -eq $Value -or $Value -eq "") {
    return 0
  }
  return [int]$Value
}

function Is-DIALSearch {
  param($Record)
  return ([string]$Record.st) -eq "urn:dial-multiscreen-org:service:dial:1"
}

function Is-AllSearch {
  param($Record)
  return ([string]$Record.st) -eq "ssdp:all"
}

function Is-DLNASearch {
  param($Record)
  return (-not (Is-DIALSearch $Record)) -and (-not (Is-AllSearch $Record)) -and [bool]$Record.matched
}

function Get-SearchRoute {
  param($Record)
  if (Is-DIALSearch $Record) {
    return "DIAL"
  }
  if (Is-AllSearch $Record) {
    return "ALL"
  }
  if (Is-DLNASearch $Record) {
    return "DLNA"
  }
  return "OTHER"
}

function Is-DLNAHTTP {
  param($Record)
  return ([string]$Record.path) -notmatch "^/dial/"
}

function Record-Key {
  param($Record, [string]$Kind)
  return ("{0}|{1}|{2}|{3}|{4}|{5}" -f $Kind, $Record.at, $Record.remoteAddr, $Record.st, $Record.path, $Record.action)
}

function Format-SearchLine {
  param($Record)
  $route = Get-SearchRoute $Record
  $locations = @($Record.responseLocations | Where-Object { $_ })
  if ($locations.Count -eq 0 -and $Record.locationURL) {
    $locations = @($Record.locationURL)
  }
  $locationText = if ($locations.Count -gt 0) { ($locations -join ",") } else { "" }
  return ("{0} SEARCH remote={1} st={2} responses={3} errors={4} mx={5} ua={6} location={7}" -f
    $route,
    $Record.remoteAddr,
    $Record.st,
    (Get-IntOrZero $Record.responses),
    (Get-IntOrZero $Record.responseErrors),
    $Record.mx,
    $Record.userAgent,
    $locationText)
}

function Format-HTTPLine {
  param($Record)
  $route = if (Is-DLNAHTTP $Record) { "DLNA" } else { "DIAL" }
  return ("{0} HTTP remote={1} {2} {3} action={4} ua={5}" -f
    $route,
    $Record.remoteAddr,
    $Record.method,
    $Record.path,
    $Record.action,
    $Record.userAgent)
}

function Invoke-Announce {
  param([string]$Url)
  try {
    Invoke-RestMethod -Method Post -TimeoutSec 10 "$Url/api/cast/compatibility/announce" | Out-Null
    Write-Check "Announce" "OK" "rediscovery packets requested"
  } catch {
    Write-Check "Announce" "WARN" $_.Exception.Message
  }
}

Write-Section "DLNA watch"
Write-Check "BaseUrl" "OK" $BaseUrl
Write-Check "Window" "OK" ("{0}s, poll {1}s" -f $Seconds, $PollSeconds)
Write-Host "Open the TV/control app discovery list while this script is running."

$seenSearches = @{}
$seenHTTP = @{}
$externalDLNASearches = 0
$externalAllSearches = 0
$externalDIALSearches = 0
$externalOtherSearches = 0
$externalDLNAHTTP = 0
$externalDIALHTTP = 0
$lastAnnounce = [DateTime]::UtcNow
$deadline = [DateTime]::UtcNow.AddSeconds($Seconds)

if (-not $IncludeHistory) {
  try {
    $baseline = Invoke-RestMethod -TimeoutSec 10 "$BaseUrl/api/cast/compatibility"
    foreach ($record in @($baseline.recentSSDPSearches)) {
      if ($null -eq $record) {
        continue
      }
      $seenSearches[(Record-Key $record "search")] = $true
    }
    foreach ($record in @($baseline.recentDLNAHTTPRequests)) {
      if ($null -eq $record) {
        continue
      }
      $seenHTTP[(Record-Key $record "http")] = $true
    }
    Write-Check "Baseline" "OK" ("ignored {0} existing search record(s), {1} existing HTTP record(s)" -f @($baseline.recentSSDPSearches).Count, @($baseline.recentDLNAHTTPRequests).Count)
  } catch {
    Write-Check "Baseline" "WARN" $_.Exception.Message
  }
}

if (-not $NoAnnounce) {
  Invoke-Announce $BaseUrl
}

while ([DateTime]::UtcNow -lt $deadline) {
  try {
    $compat = Invoke-RestMethod -TimeoutSec 10 "$BaseUrl/api/cast/compatibility"
    if ($compat.status) {
      Write-Host ("[{0}] {1}" -f (Get-Date -Format "HH:mm:ss"), $compat.status)
    }

    foreach ($record in @($compat.recentSSDPSearches)) {
      if ($null -eq $record) {
        continue
      }
      if ($record.local) {
        continue
      }
      $key = Record-Key $record "search"
      if ($seenSearches.ContainsKey($key)) {
        continue
      }
      $seenSearches[$key] = $true
      switch (Get-SearchRoute $record) {
        "DIAL" {
          $externalDIALSearches++
          Write-Check "External DIAL search" "INFO" (Format-SearchLine $record)
        }
        "ALL" {
          $externalAllSearches++
          Write-Check "External ssdp:all search" "OK" (Format-SearchLine $record)
        }
        "DLNA" {
          $externalDLNASearches++
          Write-Check "External DLNA search" "OK" (Format-SearchLine $record)
        }
        default {
          $externalOtherSearches++
          Write-Check "External other SSDP search" "INFO" (Format-SearchLine $record)
        }
      }
    }

    foreach ($record in @($compat.recentDLNAHTTPRequests)) {
      if ($null -eq $record) {
        continue
      }
      if ($record.local) {
        continue
      }
      $key = Record-Key $record "http"
      if ($seenHTTP.ContainsKey($key)) {
        continue
      }
      $seenHTTP[$key] = $true
      if (Is-DLNAHTTP $record) {
        $externalDLNAHTTP++
        Write-Check "External DLNA HTTP" "OK" (Format-HTTPLine $record)
      } else {
        $externalDIALHTTP++
        Write-Check "External DIAL HTTP" "INFO" (Format-HTTPLine $record)
      }
    }

    if (-not $NoAnnounce -and $AnnounceEverySeconds -gt 0 -and ([DateTime]::UtcNow - $lastAnnounce).TotalSeconds -ge $AnnounceEverySeconds) {
      Invoke-Announce $BaseUrl
      $lastAnnounce = [DateTime]::UtcNow
    }
  } catch {
    Write-Check "Poll" "WARN" $_.Exception.Message
  }

  $remaining = [int]([Math]::Max(0, ($deadline - [DateTime]::UtcNow).TotalSeconds))
  if ($remaining -le 0) {
    break
  }
  Start-Sleep -Seconds ([Math]::Min($PollSeconds, $remaining))
}

Write-Section "Summary"
Write-Check "External searches" $(if (($externalDLNASearches + $externalAllSearches) -gt 0) { "OK" } else { "WARN" }) ("DLNA={0}; ALL={1}; DIAL={2}; OTHER={3}" -f $externalDLNASearches, $externalAllSearches, $externalDIALSearches, $externalOtherSearches)
Write-Check "External HTTP" $(if ($externalDLNAHTTP -gt 0) { "OK" } else { "WARN" }) ("DLNA={0}; DIAL={1}" -f $externalDLNAHTTP, $externalDIALHTTP)
if (($externalDLNASearches + $externalAllSearches) -eq 0 -and $externalDLNAHTTP -eq 0) {
  Write-Check "DLNA evidence" "WARN" "no external DLNA MediaRenderer search or DLNA HTTP/SOAP was observed in this window"
  if ($RequireDLNA) {
    exit 1
  }
} else {
  Write-Check "DLNA evidence" "OK" "external DLNA targeted search, ssdp:all search, or DLNA HTTP reached CAATV"
}
exit 0
