[CmdletBinding()]
param(
  [string]$BaseUrl = $(if ($env:CAATV_BASE_URL) { $env:CAATV_BASE_URL } else { "http://127.0.0.1:4545" }),
  [string]$MulticastInterface = $(if ($env:CAATV_DLNA_INTERFACE) { $env:CAATV_DLNA_INTERFACE } else { "" }),
  [int]$ListenSeconds = 5,
  [switch]$SkipAnnounce,
  [switch]$RunMSearchProbe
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

function Get-IntOrZero {
  param($Value)
  if ($null -eq $Value -or $Value -eq "") {
    return 0
  }
  return [int]$Value
}

function Format-ResponseLocations {
  param($Record)
  $locations = @($Record.responseLocations | Where-Object { $_ })
  if ($locations.Count -eq 0 -and $Record.locationURL) {
    $locations = @($Record.locationURL)
  }
  if ($locations.Count -eq 0) {
    return ""
  }
  return ($locations -join ",")
}

function Write-CompatibilitySnapshot {
  param($Compatibility)
  if (-not $Compatibility) {
    return
  }
  if ($Compatibility.lastSSDPSearch) {
    $last = $Compatibility.lastSSDPSearch
    Write-Check "Host search record" $(if ($last.matched) { "OK" } else { "WARN" }) ("st={0}; matched={1}; responses={2}; errors={3}; remote={4}; mx={5}; ua={6}; location={7}" -f $last.st, $last.matched, (Get-IntOrZero $last.responses), (Get-IntOrZero $last.responseErrors), $last.remoteAddr, $last.mx, $last.userAgent, (Format-ResponseLocations $last))
  } else {
    Write-Check "Host search record" "WARN" "no SSDP search recorded yet"
  }
  $recentSearches = @($Compatibility.recentSSDPSearches | Where-Object { $null -ne $_ })
  if ($recentSearches.Count -gt 0) {
    $external = @($recentSearches | Where-Object { -not $_.local })
    $externalDIAL = @($external | Where-Object { $_.st -eq "urn:dial-multiscreen-org:service:dial:1" })
    $externalAll = @($external | Where-Object { $_.st -eq "ssdp:all" })
    $externalDLNA = @($external | Where-Object { $_.st -ne "urn:dial-multiscreen-org:service:dial:1" -and $_.st -ne "ssdp:all" -and $_.matched })
    $externalOther = @($external | Where-Object { $_.st -ne "urn:dial-multiscreen-org:service:dial:1" -and $_.st -ne "ssdp:all" -and -not $_.matched })
    Write-Check "Recent searches" $(if (($externalDLNA.Count + $externalAll.Count) -gt 0) { "OK" } else { "WARN" }) ("total={0}; external DLNA={1}; ALL={2}; DIAL={3}; OTHER={4}" -f $recentSearches.Count, $externalDLNA.Count, $externalAll.Count, $externalDIAL.Count, $externalOther.Count)
  }
  $recentHTTP = @($Compatibility.recentDLNAHTTPRequests | Where-Object { $null -ne $_ })
  if ($recentHTTP.Count -gt 0) {
    $externalHTTP = @($recentHTTP | Where-Object { -not $_.local })
    $externalDIALHTTP = @($externalHTTP | Where-Object { $_.path -match "^/dial/" })
    $externalDLNAHTTP = @($externalHTTP | Where-Object { $_.path -notmatch "^/dial/" })
    Write-Check "Recent HTTP" $(if ($externalDLNAHTTP.Count -gt 0) { "OK" } else { "WARN" }) ("total={0}; external DLNA={1}; DIAL={2}" -f $recentHTTP.Count, $externalDLNAHTTP.Count, $externalDIALHTTP.Count)
  } else {
    Write-Check "Recent HTTP" "WARN" "no DLNA/DIAL HTTP request recorded yet"
  }
}

function Receive-SSDPPackets {
  param(
    [System.Net.IPAddress]$LocalAddress,
    [int]$Seconds,
    [string]$AnnounceUrl = ""
  )
  $group = [System.Net.IPAddress]::Parse("239.255.255.250")
  $socket = [System.Net.Sockets.Socket]::new([System.Net.Sockets.AddressFamily]::InterNetwork, [System.Net.Sockets.SocketType]::Dgram, [System.Net.Sockets.ProtocolType]::Udp)
  $socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::Socket, [System.Net.Sockets.SocketOptionName]::ReuseAddress, $true)
  $socket.Bind([System.Net.IPEndPoint]::new([System.Net.IPAddress]::Any, 1900))
  $socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::IP, [System.Net.Sockets.SocketOptionName]::AddMembership, [System.Net.Sockets.MulticastOption]::new($group, $LocalAddress))
  $socket.ReceiveTimeout = 1000
  $deadline = [DateTime]::UtcNow.AddSeconds($Seconds)
  $buffer = New-Object byte[] 8192
  $responses = @()
  if ($AnnounceUrl) {
    try {
      Invoke-RestMethod -Method Post -TimeoutSec 10 $AnnounceUrl | Out-Null
    } catch {
      Write-Check "Announce trigger" "WARN" $_.Exception.Message
    }
  }
  while ([DateTime]::UtcNow -lt $deadline) {
    try {
      $remote = [System.Net.EndPoint]([System.Net.IPEndPoint]::new([System.Net.IPAddress]::Any, 0))
      $n = $socket.ReceiveFrom($buffer, [ref]$remote)
      $text = [System.Text.Encoding]::ASCII.GetString($buffer, 0, $n)
      if ($text -match "(?i)CAATV") {
        $responses += [pscustomobject]@{
          Remote = $remote.ToString()
          FirstLine = ($text -split "`r?`n")[0]
          Location = ([regex]::Match($text, "(?im)^LOCATION:\s*(.+)$").Groups[1].Value.Trim())
          NT = ([regex]::Match($text, "(?im)^NT:\s*(.+)$").Groups[1].Value.Trim())
          ST = ([regex]::Match($text, "(?im)^ST:\s*(.+)$").Groups[1].Value.Trim())
          NTS = ([regex]::Match($text, "(?im)^NTS:\s*(.+)$").Groups[1].Value.Trim())
          USN = ([regex]::Match($text, "(?im)^USN:\s*(.+)$").Groups[1].Value.Trim())
          DLNADOC = ([regex]::Match($text, "(?im)^X_DLNADOC:\s*(.+)$").Groups[1].Value.Trim())
        }
      }
    } catch [System.Net.Sockets.SocketException] {
      if ($_.Exception.SocketErrorCode -ne [System.Net.Sockets.SocketError]::TimedOut) {
        throw
      }
    }
  }
  $socket.Close()
  return $responses
}

function Invoke-SSDPMSearch {
  param(
    [System.Net.IPAddress]$LocalAddress,
    [int]$Seconds,
    [string]$SearchTarget = "urn:schemas-upnp-org:device:MediaRenderer:1",
    [switch]$IncludeAll
  )
  $group = [System.Net.IPAddress]::Parse("239.255.255.250")
  $groupEndPoint = [System.Net.IPEndPoint]::new($group, 1900)
  $socket = [System.Net.Sockets.Socket]::new([System.Net.Sockets.AddressFamily]::InterNetwork, [System.Net.Sockets.SocketType]::Dgram, [System.Net.Sockets.ProtocolType]::Udp)
  try {
    try {
      $socket.Bind([System.Net.IPEndPoint]::new($LocalAddress, 0))
    } catch {
      $socket.Bind([System.Net.IPEndPoint]::new([System.Net.IPAddress]::Any, 0))
    }
    $socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::IP, [System.Net.Sockets.SocketOptionName]::MulticastTimeToLive, 2)
    $socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::IP, [System.Net.Sockets.SocketOptionName]::MulticastLoopback, $true)
    $socket.ReceiveTimeout = 1000
    $message = "M-SEARCH * HTTP/1.1`r`nHOST: 239.255.255.250:1900`r`nMAN: `"ssdp:discover`"`r`nMX: 1`r`nST: $SearchTarget`r`n`r`n"
    $bytes = [System.Text.Encoding]::ASCII.GetBytes($message)
    [void]$socket.SendTo($bytes, $groupEndPoint)
    $deadline = [DateTime]::UtcNow.AddSeconds($Seconds)
    $buffer = New-Object byte[] 8192
    $responses = @()
    while ([DateTime]::UtcNow -lt $deadline) {
      try {
        $remote = [System.Net.EndPoint]([System.Net.IPEndPoint]::new([System.Net.IPAddress]::Any, 0))
        $n = $socket.ReceiveFrom($buffer, [ref]$remote)
        $text = [System.Text.Encoding]::ASCII.GetString($buffer, 0, $n)
        $isCAATV = $text -match "(?i)CAATV"
        if ($IncludeAll -or $isCAATV) {
          $responses += [pscustomobject]@{
            Remote = $remote.ToString()
            IsCAATV = $isCAATV
            FirstLine = ($text -split "`r?`n")[0]
            Location = ([regex]::Match($text, "(?im)^LOCATION:\s*(.+)$").Groups[1].Value.Trim())
            ST = ([regex]::Match($text, "(?im)^ST:\s*(.+)$").Groups[1].Value.Trim())
            USN = ([regex]::Match($text, "(?im)^USN:\s*(.+)$").Groups[1].Value.Trim())
            Server = ([regex]::Match($text, "(?im)^SERVER:\s*(.+)$").Groups[1].Value.Trim())
            DLNADOC = ([regex]::Match($text, "(?im)^X_DLNADOC:\s*(.+)$").Groups[1].Value.Trim())
          }
        }
      } catch [System.Net.Sockets.SocketException] {
        if ($_.Exception.SocketErrorCode -ne [System.Net.Sockets.SocketError]::TimedOut) {
          throw
        }
      }
    }
    return $responses
  } finally {
    $socket.Close()
  }
}

Write-Section "Host API"
$compat = $null
try {
  if (-not $SkipAnnounce) {
    $compat = Invoke-RestMethod -Method Post -TimeoutSec 10 "$BaseUrl/api/cast/compatibility/announce"
  } else {
    $hostInfo = Invoke-RestMethod -TimeoutSec 10 "$BaseUrl/api/host"
    $compat = $hostInfo.castCompatibility
  }
  Write-Check "SSDP available" "OK" ("{0}; targets={1}" -f $compat.status, $compat.lastSSDPAnnounce.targets)
  Write-Check "DLNA description" "OK" $compat.dlnaDescriptionURL
  Write-Check "DIAL app" "OK" $compat.dialAppURL
} catch {
  Write-Check "Host API" "FAIL" $_.Exception.Message
}

Write-Section "Description"
try {
  $description = Invoke-WebRequest -UseBasicParsing -TimeoutSec 10 "$BaseUrl/dlna/description.xml"
  $content = $description.Content
  Write-Check "HTTP" "OK" ("status={0}; bytes={1}" -f $description.StatusCode, $content.Length)
  Write-Check "MediaRenderer" $(if ($content.Contains("urn:schemas-upnp-org:device:MediaRenderer:2")) { "OK" } else { "FAIL" })
  Write-Check "DMR-1.50" $(if ($content.Contains("<dlna:X_DLNADOC>DMR-1.50</dlna:X_DLNADOC>")) { "OK" } else { "WARN" })
  Write-Check "Presentation URL" $(if ($content.Contains("<presentationURL>")) { "OK" } else { "WARN" })
  Write-Check "Microsoft registrar" $(if ($content.Contains("urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1")) { "OK" } else { "WARN" })
  Write-Check "Core services v2" $(if ($content.Contains("urn:schemas-upnp-org:service:AVTransport:2") -and $content.Contains("urn:schemas-upnp-org:service:RenderingControl:2") -and $content.Contains("urn:schemas-upnp-org:service:ConnectionManager:2")) { "OK" } else { "WARN" })
  Write-Check "Icon list" $(if ($content.Contains("<iconList>") -and $content.Contains("/dlna/icon.png") -and $content.Contains("/dlna/icon-120.png")) { "OK" } else { "WARN" })
  try {
    $icon = Invoke-WebRequest -UseBasicParsing -Method Head -TimeoutSec 10 "$BaseUrl/dlna/icon.png"
    Write-Check "Icon HTTP" $(if ($icon.Headers["Content-Type"] -match "image/png") { "OK" } else { "WARN" }) ("status={0}; type={1}" -f $icon.StatusCode, $icon.Headers["Content-Type"])
  } catch {
    Write-Check "Icon HTTP" "WARN" $_.Exception.Message
  }
  try {
    $largeIcon = Invoke-WebRequest -UseBasicParsing -Method Head -TimeoutSec 10 "$BaseUrl/dlna/icon-120.png"
    Write-Check "Icon 120 HTTP" $(if ($largeIcon.Headers["Content-Type"] -match "image/png") { "OK" } else { "WARN" }) ("status={0}; type={1}" -f $largeIcon.StatusCode, $largeIcon.Headers["Content-Type"])
  } catch {
    Write-Check "Icon 120 HTTP" "WARN" $_.Exception.Message
  }
} catch {
  Write-Check "Description" "FAIL" $_.Exception.Message
}

Write-Section "ConnectionManager"
try {
  $soap = "<?xml version=`"1.0`" encoding=`"utf-8`"?><s:Envelope xmlns:s=`"http://schemas.xmlsoap.org/soap/envelope/`"><s:Body><u:GetProtocolInfo xmlns:u=`"urn:schemas-upnp-org:service:ConnectionManager:1`"></u:GetProtocolInfo></s:Body></s:Envelope>"
  $protocol = Invoke-WebRequest -UseBasicParsing -Method Post -TimeoutSec 10 -Uri "$BaseUrl/dlna/control/connectionmanager" -Headers @{ SOAPAction = '"urn:schemas-upnp-org:service:ConnectionManager:1#GetProtocolInfo"' } -ContentType 'text/xml; charset="utf-8"' -Body $soap
  $protocolText = $protocol.Content
  Write-Check "HTTP" "OK" ("status={0}; bytes={1}" -f $protocol.StatusCode, $protocolText.Length)
  Write-Check "MP4 sink" $(if ($protocolText.Contains("video/mp4")) { "OK" } else { "WARN" })
  Write-Check "DLNA profiles" $(if ($protocolText.Contains("DLNA.ORG_PN=AVC_MP4") -and $protocolText.Contains("DLNA.ORG_PN=MP3")) { "OK" } else { "WARN" })
  $soapV2 = "<?xml version=`"1.0`" encoding=`"utf-8`"?><s:Envelope xmlns:s=`"http://schemas.xmlsoap.org/soap/envelope/`"><s:Body><u:GetProtocolInfo xmlns:u=`"urn:schemas-upnp-org:service:ConnectionManager:2`"></u:GetProtocolInfo></s:Body></s:Envelope>"
  $protocolV2 = Invoke-WebRequest -UseBasicParsing -Method Post -TimeoutSec 10 -Uri "$BaseUrl/dlna/control/connectionmanager" -Headers @{ SOAPAction = '"urn:schemas-upnp-org:service:ConnectionManager:2#GetProtocolInfo"' } -ContentType 'text/xml; charset="utf-8"' -Body $soapV2
  Write-Check "GetProtocolInfo v2 namespace" $(if ($protocolV2.Content.Contains('xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:2"')) { "OK" } else { "WARN" }) ("status={0}" -f $protocolV2.StatusCode)
} catch {
  Write-Check "ConnectionManager" "FAIL" $_.Exception.Message
}

Write-Section "Microsoft MediaReceiverRegistrar"
try {
  $registrarSCPD = Invoke-WebRequest -UseBasicParsing -TimeoutSec 10 "$BaseUrl/dlna/x-ms-mediareceiverregistrar.xml"
  $registrarText = $registrarSCPD.Content
  Write-Check "SCPD" "OK" ("status={0}; bytes={1}" -f $registrarSCPD.StatusCode, $registrarText.Length)
  Write-Check "Actions" $(if ($registrarText.Contains("IsAuthorized") -and $registrarText.Contains("IsValidated") -and $registrarText.Contains("RegisterDevice")) { "OK" } else { "WARN" })
  $soap = "<?xml version=`"1.0`" encoding=`"utf-8`"?><s:Envelope xmlns:s=`"http://schemas.xmlsoap.org/soap/envelope/`"><s:Body><u:IsAuthorized xmlns:u=`"urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1`"><DeviceID>diagnose</DeviceID></u:IsAuthorized></s:Body></s:Envelope>"
  $authorized = Invoke-WebRequest -UseBasicParsing -Method Post -TimeoutSec 10 -Uri "$BaseUrl/dlna/control/x-ms-mediareceiverregistrar" -Headers @{ SOAPAction = '"urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1#IsAuthorized"' } -ContentType 'text/xml; charset="utf-8"' -Body $soap
  Write-Check "IsAuthorized" $(if ($authorized.Content.Contains("<Result>1</Result>")) { "OK" } else { "WARN" }) ("status={0}" -f $authorized.StatusCode)
} catch {
  Write-Check "Microsoft registrar" "FAIL" $_.Exception.Message
}

Write-Section "SSDP Alive Capture"
$localAddress = $null
if ($MulticastInterface) {
  $localAddress = [System.Net.IPAddress]::Parse($MulticastInterface)
} elseif ($compat -and $compat.dlnaDescriptionURL) {
  $localAddress = Get-HostIPv4 $compat.dlnaDescriptionURL
}
if (-not $localAddress) {
  $localAddress = [System.Net.IPAddress]::Parse("127.0.0.1")
}
try {
  $announceUrl = ""
  if (-not $SkipAnnounce) {
    $announceUrl = "$BaseUrl/api/cast/compatibility/announce"
  }
  $packets = Receive-SSDPPackets -LocalAddress $localAddress -Seconds $ListenSeconds -AnnounceUrl $announceUrl
  $unique = $packets | Sort-Object NT, ST, USN, Location -Unique
  if ($unique.Count -gt 0) {
    Write-Check "Capture" "OK" ("{0} unique CAATV packets on {1}" -f $unique.Count, $localAddress)
    $dlnaDocPackets = @($unique | Where-Object { $_.Location -match "/dlna/description\.xml" -and $_.DLNADOC -eq "DMR-1.50" })
    Write-Check "DLNA SSDP X_DLNADOC" $(if ($dlnaDocPackets.Count -gt 0) { "OK" } else { "WARN" }) ("{0} DLNA packet(s) with X_DLNADOC=DMR-1.50" -f $dlnaDocPackets.Count)
    $unique | Format-Table -AutoSize
  } else {
    Write-Check "Capture" "WARN" ("no CAATV packets captured on {0}; rerun while pressing rediscover in the app" -f $localAddress)
  }
} catch {
  Write-Check "Capture" "FAIL" $_.Exception.Message
}

Write-Section "Server records"
try {
  $snapshot = Invoke-RestMethod -TimeoutSec 10 "$BaseUrl/api/cast/compatibility"
  Write-CompatibilitySnapshot $snapshot
} catch {
  Write-Check "Server records" "WARN" $_.Exception.Message
}

Write-Section "SSDP M-SEARCH Probe"
if (-not $RunMSearchProbe) {
  Write-Check "Probe" "INFO" "skipped by default on Windows because same-host M-SEARCH can perturb the local UDP/HTTP stack; use dlna-field-test.ps1 or pass -RunMSearchProbe when explicitly testing the same-host probe"
} else {
try {
  $searchResponses = Invoke-SSDPMSearch -LocalAddress $localAddress -Seconds $ListenSeconds
  $uniqueSearch = $searchResponses | Sort-Object ST, USN, Location -Unique
  if ($uniqueSearch.Count -gt 0) {
    Write-Check "Probe" "OK" ("{0} unique CAATV response(s) to MediaRenderer search" -f $uniqueSearch.Count)
    $uniqueSearch | Format-Table -AutoSize
  } else {
    Write-Check "Probe" "WARN" "no CAATV M-SEARCH response observed from this same-host probe; alive capture is more authoritative on Windows"
  }
  $rendererV2Responses = Invoke-SSDPMSearch -LocalAddress $localAddress -Seconds $ListenSeconds -SearchTarget "urn:schemas-upnp-org:device:MediaRenderer:2"
  $uniqueRendererV2 = $rendererV2Responses | Sort-Object ST, USN, Location -Unique
  if ($uniqueRendererV2.Count -gt 0) {
    $matchingV2 = @($uniqueRendererV2 | Where-Object { $_.ST -eq "urn:schemas-upnp-org:device:MediaRenderer:2" })
    Write-Check "MediaRenderer v2 probe" $(if ($matchingV2.Count -gt 0) { "OK" } else { "WARN" }) ("{0} unique CAATV response(s), {1} with matching ST v2" -f $uniqueRendererV2.Count, $matchingV2.Count)
    $uniqueRendererV2 | Format-Table -AutoSize
  } else {
    Write-Check "MediaRenderer v2 probe" "WARN" "no same-host MediaRenderer:2 M-SEARCH response observed"
  }
  $registrarResponses = Invoke-SSDPMSearch -LocalAddress $localAddress -Seconds $ListenSeconds -SearchTarget "urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1"
  $uniqueRegistrar = $registrarResponses | Sort-Object ST, USN, Location -Unique
  if ($uniqueRegistrar.Count -gt 0) {
    Write-Check "Microsoft probe" "OK" ("{0} unique CAATV registrar response(s)" -f $uniqueRegistrar.Count)
    $uniqueRegistrar | Format-Table -AutoSize
  } else {
    Write-Check "Microsoft probe" "WARN" "no same-host registrar M-SEARCH response observed"
  }
  $allResponses = Invoke-SSDPMSearch -LocalAddress $localAddress -Seconds $ListenSeconds -SearchTarget "ssdp:all" -IncludeAll
  $externalResponses = @($allResponses | Where-Object { -not $_.IsCAATV } | Sort-Object Remote, ST, Location -Unique)
  if ($externalResponses.Count -gt 0) {
    Write-Check "External SSDP devices" "OK" ("{0} non-CAATV response(s) to ssdp:all" -f $externalResponses.Count)
    $externalResponses | Select-Object Remote, ST, Location, Server | Format-Table -AutoSize
  } else {
    Write-Check "External SSDP devices" "WARN" "no non-CAATV response to ssdp:all observed from this host"
  }
  try {
    $postProbeCompatibility = Invoke-RestMethod -TimeoutSec 10 "$BaseUrl/api/cast/compatibility"
    if ($postProbeCompatibility.lastSSDPSearch) {
      $last = $postProbeCompatibility.lastSSDPSearch
      Write-Check "Host search record" $(if ($last.matched) { "OK" } else { "WARN" }) ("st={0}; matched={1}; responses={2}; errors={3}; remote={4}; mx={5}; ua={6}; location={7}" -f $last.st, $last.matched, (Get-IntOrZero $last.responses), (Get-IntOrZero $last.responseErrors), $last.remoteAddr, $last.mx, $last.userAgent, (Format-ResponseLocations $last))
    }
    if ($postProbeCompatibility.recentSSDPSearches) {
      Write-Check "Recent searches" "OK" ("{0} recorded search(es)" -f $postProbeCompatibility.recentSSDPSearches.Count)
      $matchedRecent = @($postProbeCompatibility.recentSSDPSearches | Where-Object { $_.matched -and ([int]$_.responses -gt 0) })
      $externalRecent = @($postProbeCompatibility.recentSSDPSearches | Where-Object { -not $_.local })
      $rendererProbeRecord = @($postProbeCompatibility.recentSSDPSearches | Where-Object { $_.local -and $_.st -eq "urn:schemas-upnp-org:device:MediaRenderer:1" -and $_.matched -and ([int]$_.responses -gt 0) } | Select-Object -Last 1)
      $rendererV2ProbeRecord = @($postProbeCompatibility.recentSSDPSearches | Where-Object { $_.local -and $_.st -eq "urn:schemas-upnp-org:device:MediaRenderer:2" -and $_.matched -and ([int]$_.responses -gt 0) } | Select-Object -Last 1)
      $registrarProbeRecord = @($postProbeCompatibility.recentSSDPSearches | Where-Object { $_.local -and $_.st -eq "urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1" -and $_.matched -and ([int]$_.responses -gt 0) } | Select-Object -Last 1)
      if ($rendererProbeRecord.Count -gt 0) {
        Write-Check "Server MediaRenderer response record" "OK" ("responses={0}; errors={1}; location={2}" -f (Get-IntOrZero $rendererProbeRecord[0].responses), (Get-IntOrZero $rendererProbeRecord[0].responseErrors), (Format-ResponseLocations $rendererProbeRecord[0]))
      } else {
        Write-Check "Server MediaRenderer response record" "WARN" "no local MediaRenderer probe response record"
      }
      if ($rendererV2ProbeRecord.Count -gt 0) {
        Write-Check "Server MediaRenderer v2 response record" "OK" ("responses={0}; errors={1}; location={2}" -f (Get-IntOrZero $rendererV2ProbeRecord[0].responses), (Get-IntOrZero $rendererV2ProbeRecord[0].responseErrors), (Format-ResponseLocations $rendererV2ProbeRecord[0]))
      } else {
        Write-Check "Server MediaRenderer v2 response record" "WARN" "no local MediaRenderer:2 probe response record"
      }
      if ($registrarProbeRecord.Count -gt 0) {
        Write-Check "Server registrar response record" "OK" ("responses={0}; errors={1}; location={2}" -f (Get-IntOrZero $registrarProbeRecord[0].responses), (Get-IntOrZero $registrarProbeRecord[0].responseErrors), (Format-ResponseLocations $registrarProbeRecord[0]))
      } else {
        Write-Check "Server registrar response record" "WARN" "no local Microsoft registrar probe response record"
      }
      if ($matchedRecent.Count -gt 0) {
        Write-Check "Recent matched searches" "OK" ("{0} matched search(es) with responses" -f $matchedRecent.Count)
      } else {
        Write-Check "Recent matched searches" "WARN" "no recent matched search with responses"
      }
      if ($externalRecent.Count -gt 0) {
        Write-Check "External searches" "OK" ("{0} non-local search record(s)" -f $externalRecent.Count)
        $externalDIAL = @($externalRecent | Where-Object { $_.st -eq "urn:dial-multiscreen-org:service:dial:1" })
        $externalDLNA = @($externalRecent | Where-Object { $_.st -ne "urn:dial-multiscreen-org:service:dial:1" -and $_.matched })
        $externalOther = @($externalRecent | Where-Object { $_.st -ne "urn:dial-multiscreen-org:service:dial:1" -and -not $_.matched })
        Write-Check "External search split" $(if ($externalDLNA.Count -gt 0) { "OK" } else { "WARN" }) ("DLNA={0}; DIAL={1}; OTHER={2}" -f $externalDLNA.Count, $externalDIAL.Count, $externalOther.Count)
      } else {
        Write-Check "External searches" "WARN" "no non-local SSDP search recorded; ask the TV/control app to refresh discovery, then rerun"
      }
      $postProbeCompatibility.recentSSDPSearches |
        Select-Object at, remoteAddr, @{ Name = "local"; Expression = { [bool]$_.local } }, st, mx, userAgent, matched, responses, @{ Name = "responseErrors"; Expression = { Get-IntOrZero $_.responseErrors } }, @{ Name = "locations"; Expression = { Format-ResponseLocations $_ } } |
        Format-Table -AutoSize
    }
    if ($postProbeCompatibility.lastDLNAHTTPRequest) {
      $lastHTTP = $postProbeCompatibility.lastDLNAHTTPRequest
      Write-Check "Last DLNA HTTP" "OK" ("{0} {1}; action={2}; remote={3}" -f $lastHTTP.method, $lastHTTP.path, $lastHTTP.action, $lastHTTP.remoteAddr)
    } else {
      Write-Check "Last DLNA HTTP" "WARN" "no DLNA description/SCPD/control HTTP request recorded yet"
    }
    if ($postProbeCompatibility.recentDLNAHTTPRequests) {
      Write-Check "Recent DLNA HTTP" "OK" ("{0} recorded HTTP request(s)" -f $postProbeCompatibility.recentDLNAHTTPRequests.Count)
      $externalHTTP = @($postProbeCompatibility.recentDLNAHTTPRequests | Where-Object { -not $_.local })
      if ($externalHTTP.Count -gt 0) {
        Write-Check "External DLNA HTTP" "OK" ("{0} non-local HTTP request(s)" -f $externalHTTP.Count)
        $externalDIALHTTP = @($externalHTTP | Where-Object { $_.path -match "^/dial/" })
        $externalDLNAHTTP = @($externalHTTP | Where-Object { $_.path -notmatch "^/dial/" })
        Write-Check "External HTTP split" $(if ($externalDLNAHTTP.Count -gt 0) { "OK" } else { "WARN" }) ("DLNA={0}; DIAL={1}" -f $externalDLNAHTTP.Count, $externalDIALHTTP.Count)
      } else {
        Write-Check "External DLNA HTTP" "WARN" "no non-local DLNA/DIAL HTTP request recorded yet"
      }
      $postProbeCompatibility.recentDLNAHTTPRequests |
        Select-Object at, remoteAddr, @{ Name = "local"; Expression = { [bool]$_.local } }, method, path, action, userAgent |
        Format-Table -AutoSize
    }
  } catch {
    Write-Check "Host search record" "WARN" $_.Exception.Message
  }
} catch {
  Write-Check "Probe" "FAIL" $_.Exception.Message
}
}

Write-Section "Firewall"
try {
  $currentPrograms = @{}
  try {
    $baseUri = [Uri]$BaseUrl
    $port = $baseUri.Port
    if ($port -le 0) {
      $port = if ($baseUri.Scheme -eq "https") { 443 } else { 80 }
    }
    Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue | ForEach-Object {
      try {
        $process = Get-Process -Id $_.OwningProcess -ErrorAction SilentlyContinue
        if ($process -and $process.Path) {
          $currentPrograms[[Environment]::ExpandEnvironmentVariables($process.Path).ToLowerInvariant()] = $true
        }
      } catch {
      }
    }
  } catch {
  }
  $rawRules = Get-NetFirewallRule -Enabled True -Direction Inbound | Where-Object {
    $_.DisplayName -match "CAATV|caatv|DLNA|UPnP|SSDP"
  }
  $rules = @($rawRules | ForEach-Object {
    $rule = $_
    $program = ""
    if ($rule.Action -eq "Block") {
      try {
        $appFilter = $rule | Get-NetFirewallApplicationFilter -ErrorAction SilentlyContinue
        if ($appFilter -and $appFilter.Program -and $appFilter.Program -ne "Any") {
          $program = $appFilter.Program
        }
      } catch {
        $program = ""
      }
    }
    $programExists = $false
    $stale = $false
    if ($program) {
      $expandedProgram = [Environment]::ExpandEnvironmentVariables($program)
      $programExists = Test-Path -LiteralPath $expandedProgram
      $stale = ($rule.Action -eq "Block" -and -not $programExists)
      $currentServer = $currentPrograms.ContainsKey($expandedProgram.ToLowerInvariant())
    } else {
      $currentServer = $false
    }
    [pscustomobject]@{
      DisplayName = $rule.DisplayName
      Action = $rule.Action
      Profile = $rule.Profile
      Direction = $rule.Direction
      Enabled = $rule.Enabled
      Program = $program
      CurrentServer = $currentServer
      Stale = $stale
    }
  })
  $rules | Format-Table -AutoSize
  $blocked = $rules | Where-Object { $_.Action -eq "Block" -and $_.CurrentServer }
  $otherBlocked = $rules | Where-Object { $_.Action -eq "Block" -and -not $_.CurrentServer -and -not $_.Stale }
  $staleBlocked = $rules | Where-Object { $_.Action -eq "Block" -and $_.Stale }
  if ($staleBlocked) {
    Write-Check "Stale blocking rules" "WARN" ("{0} stale block rule(s) reference missing validation binaries; remove from Windows Defender Firewall as admin if desired" -f $staleBlocked.Count)
  }
  if ($blocked) {
    Write-Check "Blocking rules" "WARN" ("{0} enabled inbound block rule(s) target the current CAATV server binary" -f $blocked.Count)
  } else {
    Write-Check "Blocking rules" "OK" "no enabled inbound block rules target the current CAATV server binary"
  }
  if ($otherBlocked) {
    Write-Check "Other CAATV block rules" "INFO" ("{0} block rule(s) target other CAATV validation binaries, not the current listener" -f $otherBlocked.Count)
  }
  Write-Check "Firewall helper" "INFO" "run scripts\dlna-firewall.ps1 from an elevated PowerShell to create explicit CAATV TCP 4545 and SSDP UDP 1900 allow rules"
} catch {
  Write-Check "Firewall query" "WARN" $_.Exception.Message
}
