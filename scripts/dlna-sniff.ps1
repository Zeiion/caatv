[CmdletBinding()]
param(
  [string]$BaseUrl = $(if ($env:CAATV_BASE_URL) { $env:CAATV_BASE_URL } else { "http://127.0.0.1:4545" }),
  [string]$LocalAddress = $(if ($env:CAATV_DLNA_INTERFACE) { $env:CAATV_DLNA_INTERFACE } else { "" }),
  [int]$Seconds = 60,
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

function Get-HostIPv4 {
  param([string]$RawUrl)
  try {
    $uri = [Uri]$RawUrl
    $ip = $null
    if ([System.Net.IPAddress]::TryParse($uri.Host, [ref]$ip)) {
      return $ip
    }
  } catch {
  }
  return $null
}

function Get-SSDPHeader {
  param([string]$Text, [string]$Name)
  return ([regex]::Match($Text, ("(?im)^{0}:\s*(.+)$" -f [regex]::Escape($Name))).Groups[1].Value.Trim())
}

function Get-IntOrZero {
  param($Value)
  if ($null -eq $Value -or $Value -eq "") {
    return 0
  }
  return [int]$Value
}

function ConvertFrom-SSDPMessage {
  param([string]$Text, [string]$Remote)
  $ua = Get-SSDPHeader $Text "USER-AGENT"
  if (-not $ua) {
    $ua = Get-SSDPHeader $Text "X-User-Agent"
  }
  [pscustomobject]@{
    At = [DateTime]::Now
    Remote = $Remote
    FirstLine = ($Text -split "`r?`n")[0]
    ST = Get-SSDPHeader $Text "ST"
    MAN = (Get-SSDPHeader $Text "MAN").Trim('"')
    MX = Get-SSDPHeader $Text "MX"
    UserAgent = $ua
    Location = Get-SSDPHeader $Text "LOCATION"
    USN = Get-SSDPHeader $Text "USN"
  }
}

function Get-SearchRoute {
  param($Record)
  $st = [string]$Record.ST
  if ($st -eq "urn:dial-multiscreen-org:service:dial:1") {
    return "DIAL"
  }
  if ($st -eq "ssdp:all") {
    return "ALL"
  }
  if ($st -match "(?i)(MediaRenderer|AVTransport|RenderingControl|ConnectionManager|X_MS_MediaReceiverRegistrar)") {
    return "DLNA"
  }
  return "OTHER"
}

function Format-SearchLine {
  param($Record)
  $route = Get-SearchRoute $Record
  $parts = @(
    ("route={0}" -f $route),
    ("remote={0}" -f $Record.Remote),
    ("st={0}" -f $(if ($Record.ST) { $Record.ST } else { "-" })),
    ("mx={0}" -f $(if ($Record.MX) { $Record.MX } else { "-" }))
  )
  if ($Record.UserAgent) {
    $parts += "ua=$($Record.UserAgent)"
  }
  return ($parts -join " ")
}

function Format-ServerSearchLine {
  param($Record)
  $route = Get-SearchRoute $Record
  $locations = @($Record.responseLocations | Where-Object { $_ })
  if ($locations.Count -eq 0 -and $Record.locationURL) {
    $locations = @($Record.locationURL)
  }
  $locationText = if ($locations.Count -gt 0) { ($locations -join ",") } else { "-" }
  $parts = @(
    ("route={0}" -f $route),
    ("remote={0}" -f $Record.remoteAddr),
    ("st={0}" -f $(if ($Record.st) { $Record.st } else { "-" })),
    ("responses={0}" -f (Get-IntOrZero $Record.responses)),
    ("errors={0}" -f (Get-IntOrZero $Record.responseErrors)),
    ("locations={0}" -f $locationText)
  )
  if ($Record.userAgent) {
    $parts += "ua=$($Record.userAgent)"
  }
  return ($parts -join " ")
}

function Is-LocalRemote {
  param([string]$Remote, [System.Net.IPAddress]$LocalIP)
  $hostPart = $Remote
  if ($Remote -match "^\[(.+)\]:(\d+)$") {
    $hostPart = $Matches[1]
  } elseif ($Remote -match "^(.+):(\d+)$") {
    $hostPart = $Matches[1]
  }
  $remoteIP = $null
  if (-not [System.Net.IPAddress]::TryParse($hostPart, [ref]$remoteIP)) {
    return $false
  }
  if ($remoteIP.IsLoopback) {
    return $true
  }
  return $LocalIP -and $remoteIP.Equals($LocalIP)
}

function Get-Compatibility {
  param([string]$Url)
  try {
    return Invoke-RestMethod -TimeoutSec 5 "$Url/api/cast/compatibility"
  } catch {
    return $null
  }
}

function Get-SearchKey {
  param($Record)
  return "{0}|{1}|{2}|{3}" -f $Record.at, $Record.remoteAddr, $Record.st, $Record.mx
}

function Get-RecentSearches {
  param($Compatibility)
  if (-not $Compatibility -or -not $Compatibility.recentSSDPSearches) {
    return @()
  }
  return @($Compatibility.recentSSDPSearches | Where-Object { $null -ne $_ })
}

Write-Section "SSDP sniff"
$compat = Get-Compatibility $BaseUrl
if (-not $LocalAddress -and $compat -and $compat.dlnaDescriptionURL) {
  $ip = Get-HostIPv4 $compat.dlnaDescriptionURL
  if ($ip) {
    $LocalAddress = $ip.ToString()
  }
}
if (-not $LocalAddress) {
  $ip = Get-HostIPv4 $BaseUrl
  if ($ip) {
    $LocalAddress = $ip.ToString()
  }
}
if (-not $LocalAddress -or $LocalAddress -eq "127.0.0.1") {
  Write-Check "Local IPv4" "FAIL" "pass -LocalAddress with the LAN IP shown by CAATV, for example 192.168.1.3"
  exit 1
}
$localIP = [System.Net.IPAddress]::Parse($LocalAddress)
Write-Check "Local IPv4" "OK" $localIP
Write-Check "Window" "OK" ("{0}s" -f $Seconds)

$baselineKeys = @{}
foreach ($record in (Get-RecentSearches $compat)) {
  $baselineKeys[(Get-SearchKey $record)] = $true
}
if ($compat) {
  Write-Check "Server baseline" "OK" ("{0} existing server search record(s)" -f $baselineKeys.Count)
} else {
  Write-Check "Server baseline" "WARN" "could not read CAATV compatibility endpoint"
}

$group = [System.Net.IPAddress]::Parse("239.255.255.250")
$socket = [System.Net.Sockets.Socket]::new([System.Net.Sockets.AddressFamily]::InterNetwork, [System.Net.Sockets.SocketType]::Dgram, [System.Net.Sockets.ProtocolType]::Udp)
$socket.ExclusiveAddressUse = $false
$socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::Socket, [System.Net.Sockets.SocketOptionName]::ReuseAddress, $true)
$socket.Bind([System.Net.IPEndPoint]::new([System.Net.IPAddress]::Any, 1900))
$socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::IP, [System.Net.Sockets.SocketOptionName]::AddMembership, [System.Net.Sockets.MulticastOption]::new($group, $localIP))
$socket.ReceiveTimeout = 500

$deadline = [DateTime]::UtcNow.AddSeconds($Seconds)
$buffer = New-Object byte[] 8192
$counts = @{ DLNA = 0; DIAL = 0; ALL = 0; OTHER = 0; LOCAL = 0 }
$rawRecords = @()
try {
  while ([DateTime]::UtcNow -lt $deadline) {
    try {
      $remote = [System.Net.EndPoint]([System.Net.IPEndPoint]::new([System.Net.IPAddress]::Any, 0))
      $n = $socket.ReceiveFrom($buffer, [ref]$remote)
      $text = [System.Text.Encoding]::ASCII.GetString($buffer, 0, $n)
      if ($text -notmatch "(?i)^M-SEARCH\s+\*\s+HTTP/1\.1" -or $text -notmatch "(?i)ssdp:discover") {
        continue
      }
      $record = ConvertFrom-SSDPMessage $text $remote.ToString()
      $isLocal = Is-LocalRemote $record.Remote $localIP
      if ($isLocal -and -not $IncludeLocal) {
        $counts.LOCAL++
        continue
      }
      $route = Get-SearchRoute $record
      $counts[$route]++
      $rawRecords += $record
      Write-Check "M-SEARCH" "INFO" (Format-SearchLine $record)
    } catch [System.Net.Sockets.SocketException] {
      if ($_.Exception.SocketErrorCode -ne [System.Net.Sockets.SocketError]::TimedOut) {
        throw
      }
    }
  }
} finally {
  $socket.Close()
}

Write-Section "Summary"
Write-Check "Raw M-SEARCH" $(if (($counts.DLNA + $counts.ALL) -gt 0) { "OK" } else { "WARN" }) ("DLNA={0}; ALL={1}; DIAL={2}; OTHER={3}; localIgnored={4}" -f $counts.DLNA, $counts.ALL, $counts.DIAL, $counts.OTHER, $counts.LOCAL)
if (($counts.DLNA + $counts.ALL + $counts.DIAL + $counts.OTHER) -eq 0) {
  Write-Check "Network evidence" "WARN" "no external SSDP M-SEARCH reached this host in the sniff window"
}

$after = Get-Compatibility $BaseUrl
if ($after) {
  $newServerRecords = @()
  foreach ($record in (Get-RecentSearches $after)) {
    $key = Get-SearchKey $record
    if (-not $baselineKeys.ContainsKey($key) -and ($IncludeLocal -or -not $record.local)) {
      $newServerRecords += $record
    }
  }
  $serverDLNA = @()
  $serverALL = @()
  $serverDIAL = @()
  $serverOther = @()
  $responseWrites = 0
  $responseErrors = 0
  $locations = @{}
  foreach ($record in $newServerRecords) {
    $route = Get-SearchRoute $record
    switch ($route) {
      "DLNA" { $serverDLNA += $record }
      "ALL" { $serverALL += $record }
      "DIAL" { $serverDIAL += $record }
      default { $serverOther += $record }
    }
    $responseWrites += (Get-IntOrZero $record.responses)
    $responseErrors += (Get-IntOrZero $record.responseErrors)
    foreach ($location in @($record.responseLocations | Where-Object { $_ })) {
      $locations[[string]$location] = $true
    }
    if ($record.locationURL) {
      $locations[[string]$record.locationURL] = $true
    }
    Write-Check "Server search" "INFO" (Format-ServerSearchLine $record)
  }
  $locationText = if ($locations.Count -gt 0) { (($locations.Keys | Sort-Object) -join ",") } else { "-" }
  $serverDLNAOrAll = $serverDLNA.Count + $serverALL.Count
  Write-Check "Server records" $(if ($serverDLNAOrAll -gt 0) { "OK" } else { "WARN" }) ("DLNA={0}; ALL={1}; DIAL={2}; OTHER={3}" -f $serverDLNA.Count, $serverALL.Count, $serverDIAL.Count, $serverOther.Count)
  Write-Check "Server response writes" $(if ($responseWrites -gt 0 -and $responseErrors -eq 0) { "OK" } elseif ($responseErrors -gt 0) { "WARN" } else { "WARN" }) ("DLNA={0}; ALL={1}; DIAL={2}; OTHER={3}; responses={4}; errors={5}; locations={6}" -f $serverDLNA.Count, $serverALL.Count, $serverDIAL.Count, $serverOther.Count, $responseWrites, $responseErrors, $locationText)
} else {
  Write-Check "Server records" "WARN" "could not read CAATV compatibility endpoint after sniff"
}
