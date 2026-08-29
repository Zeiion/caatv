[CmdletBinding()]
param(
  [string]$BaseUrl = $(if ($env:CAATV_BASE_URL) { $env:CAATV_BASE_URL } else { "" }),
  [string]$LocalAddress = $(if ($env:CAATV_DLNA_INTERFACE) { $env:CAATV_DLNA_INTERFACE } else { "" }),
  [int]$Seconds = 6,
  [int]$Mx = 1,
  [string[]]$Targets = @(
    "urn:schemas-upnp-org:device:MediaRenderer:1",
    "urn:schemas-upnp-org:device:MediaRenderer:2",
    "urn:schemas-upnp-org:service:AVTransport:2",
    "urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1",
    "ssdp:all"
  ),
  [switch]$SkipHTTP,
  [switch]$IncludeAll
)

$ErrorActionPreference = "Stop"
$script:FailureCount = 0

function Write-Section {
  param([string]$Title)
  Write-Host ""
  Write-Host "== $Title =="
}

function Write-Check {
  param([string]$Name, [string]$Status, [string]$Detail = "")
  if ($Status -eq "FAIL") {
    $script:FailureCount++
  }
  if ($Detail) {
    Write-Host ("[{0}] {1}: {2}" -f $Status, $Name, $Detail)
  } else {
    Write-Host ("[{0}] {1}" -f $Status, $Name)
  }
}

function Test-UsableIPv4 {
  param([System.Net.IPAddress]$Address)
  if (-not $Address) {
    return $false
  }
  $bytes = $Address.GetAddressBytes()
  if ($bytes.Length -ne 4) {
    return $false
  }
  if ($bytes[0] -eq 0 -or $bytes[0] -eq 127) {
    return $false
  }
  if ($bytes[0] -eq 169 -and $bytes[1] -eq 254) {
    return $false
  }
  return $true
}

function Resolve-LocalIPv4 {
  param([string]$Value)
  if ($Value) {
    $parsed = [System.Net.IPAddress]::Any
    if (-not [System.Net.IPAddress]::TryParse($Value, [ref]$parsed) -or -not (Test-UsableIPv4 $parsed)) {
      throw "LocalAddress is not a usable IPv4 address: $Value"
    }
    return $parsed
  }

  $candidates = @()
  try {
    $candidates += Get-NetIPConfiguration |
      Where-Object { $_.NetAdapter.Status -eq "Up" -and $_.IPv4Address.IPAddress -and $_.IPv4DefaultGateway } |
      ForEach-Object { $_.IPv4Address.IPAddress }
  } catch {
  }

  try {
    $candidates += [System.Net.NetworkInformation.NetworkInterface]::GetAllNetworkInterfaces() |
      Where-Object {
        $_.OperationalStatus -eq [System.Net.NetworkInformation.OperationalStatus]::Up -and
        $_.NetworkInterfaceType -ne [System.Net.NetworkInformation.NetworkInterfaceType]::Loopback
      } |
      ForEach-Object { $_.GetIPProperties().UnicastAddresses } |
      Where-Object { $_.Address.AddressFamily -eq [System.Net.Sockets.AddressFamily]::InterNetwork } |
      ForEach-Object { $_.Address.ToString() }
  } catch {
  }

  foreach ($candidate in @($candidates | Select-Object -Unique)) {
    $parsed = [System.Net.IPAddress]::Any
    if ([System.Net.IPAddress]::TryParse([string]$candidate, [ref]$parsed) -and (Test-UsableIPv4 $parsed)) {
      return $parsed
    }
  }

  throw "No usable IPv4 address found. Pass -LocalAddress 192.168.x.x from the same LAN as the TV/control point."
}

function Get-SSDPHeader {
  param([string]$Text, [string]$Name)
  $match = [regex]::Match($Text, ("(?im)^{0}\s*:\s*(.+)$" -f [regex]::Escape($Name)))
  if ($match.Success) {
    return $match.Groups[1].Value.Trim()
  }
  return ""
}

function ConvertFrom-SSDPMessage {
  param([string]$Text, [string]$Remote)
  [pscustomobject]@{
    Remote = $Remote
    IsCAATV = ($Text -match "(?i)CAATV")
    FirstLine = (($Text -split "`r?`n") | Select-Object -First 1)
    Location = Get-SSDPHeader $Text "LOCATION"
    ST = Get-SSDPHeader $Text "ST"
    NT = Get-SSDPHeader $Text "NT"
    USN = Get-SSDPHeader $Text "USN"
    Server = Get-SSDPHeader $Text "SERVER"
    DLNADOC = Get-SSDPHeader $Text "X_DLNADOC"
  }
}

function Invoke-MSearch {
  param(
    [System.Net.IPAddress]$Address,
    [string[]]$SearchTargets,
    [int]$WaitSeconds,
    [int]$DiscoverMx
  )

  $group = [System.Net.IPAddress]::Parse("239.255.255.250")
  $groupEndPoint = [System.Net.IPEndPoint]::new($group, 1900)
  $socket = [System.Net.Sockets.Socket]::new(
    [System.Net.Sockets.AddressFamily]::InterNetwork,
    [System.Net.Sockets.SocketType]::Dgram,
    [System.Net.Sockets.ProtocolType]::Udp
  )
  try {
    $socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::Socket, [System.Net.Sockets.SocketOptionName]::ReuseAddress, $true)
    try {
      $socket.Bind([System.Net.IPEndPoint]::new($Address, 0))
    } catch {
      $socket.Bind([System.Net.IPEndPoint]::new([System.Net.IPAddress]::Any, 0))
    }
    $socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::IP, [System.Net.Sockets.SocketOptionName]::MulticastTimeToLive, 2)
    $socket.SetSocketOption([System.Net.Sockets.SocketOptionLevel]::IP, [System.Net.Sockets.SocketOptionName]::MulticastLoopback, $true)
    $socket.ReceiveTimeout = 1000

    $ua = "CAATV-DLNA-ControlPointProbe/1.0 UPnP/1.0 PowerShell/$($PSVersionTable.PSVersion)"
    foreach ($round in 1..2) {
      foreach ($target in $SearchTargets) {
        $message = "M-SEARCH * HTTP/1.1`r`nHOST: 239.255.255.250:1900`r`nMAN: `"ssdp:discover`"`r`nMX: $DiscoverMx`r`nST: $target`r`nUSER-AGENT: $ua`r`n`r`n"
        $bytes = [System.Text.Encoding]::ASCII.GetBytes($message)
        [void]$socket.SendTo($bytes, $groupEndPoint)
      }
      if ($round -eq 1) {
        Start-Sleep -Milliseconds 250
      }
    }

    $deadline = [DateTime]::UtcNow.AddSeconds($WaitSeconds)
    $buffer = New-Object byte[] 8192
    $responses = @()
    while ([DateTime]::UtcNow -lt $deadline) {
      try {
        $remote = [System.Net.EndPoint]([System.Net.IPEndPoint]::new([System.Net.IPAddress]::Any, 0))
        $n = $socket.ReceiveFrom($buffer, [ref]$remote)
        $text = [System.Text.Encoding]::ASCII.GetString($buffer, 0, $n)
        $parsed = ConvertFrom-SSDPMessage $text $remote.ToString()
        if ($IncludeAll -or $parsed.IsCAATV -or $parsed.ST -match "MediaRenderer|X_MS_MediaReceiverRegistrar") {
          $responses += $parsed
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

function Get-RootBaseUrl {
  param([string]$InputUrl)
  $uri = [Uri]$InputUrl
  return "$($uri.Scheme)://$($uri.Authority)"
}

function Get-DescriptionUrl {
  param([string]$InputUrl)
  if ($InputUrl -match "(?i)/description\.xml($|\?)") {
    return $InputUrl
  }
  return (([string]$InputUrl).TrimEnd([char]"/") + "/dlna/description.xml")
}

function Get-URLBase {
  param([string]$DescriptionUrl, [string]$DescriptionText)
  $match = [regex]::Match($DescriptionText, "(?is)<URLBase>\s*([^<]+?)\s*</URLBase>")
  if ($match.Success -and $match.Groups[1].Value.Trim()) {
    return $match.Groups[1].Value.Trim().TrimEnd([char]"/")
  }
  return Get-RootBaseUrl $DescriptionUrl
}

function Resolve-UPnPUrl {
  param([string]$Base, [string]$Path)
  if (-not $Path) {
    return ""
  }
  try {
    $candidate = [Uri]$Path
    if ($candidate.IsAbsoluteUri) {
      return $candidate.AbsoluteUri
    }
  } catch {
  }
  $baseUri = [Uri]($Base.TrimEnd([char]"/") + "/")
  if ($Path.StartsWith("/")) {
    return "$($baseUri.Scheme)://$($baseUri.Authority)$Path"
  }
  return ([Uri]::new($baseUri, $Path)).AbsoluteUri
}

function Invoke-CAATVHTTPValidation {
  param([string]$InputUrl, [string]$Label)

  $descriptionUrl = Get-DescriptionUrl $InputUrl
  Write-Section $Label
  try {
    $description = Invoke-WebRequest -UseBasicParsing -TimeoutSec 10 -Uri $descriptionUrl
    $descriptionText = [string]$description.Content
    $base = Get-URLBase $descriptionUrl $descriptionText
    Write-Check "Description HTTP" "OK" ("status={0}; bytes={1}; url={2}" -f $description.StatusCode, $descriptionText.Length, $descriptionUrl)
    Write-Check "CAATV marker" $(if ($descriptionText -match "CAATV") { "OK" } else { "WARN" })
    Write-Check "MediaRenderer" $(if ($descriptionText.Contains("urn:schemas-upnp-org:device:MediaRenderer:2")) { "OK" } else { "FAIL" })
    Write-Check "DMR-1.50" $(if ($descriptionText.Contains("<dlna:X_DLNADOC>DMR-1.50</dlna:X_DLNADOC>")) { "OK" } else { "WARN" })
    Write-Check "URLBase" "OK" $base
    Write-Check "Relative service URLs" $(if ($descriptionText.Contains("<SCPDURL>/dlna/connectionmanager.xml</SCPDURL>")) { "OK" } else { "WARN" })
    Write-Check "Core services v2" $(if ($descriptionText.Contains("urn:schemas-upnp-org:service:AVTransport:2") -and $descriptionText.Contains("urn:schemas-upnp-org:service:RenderingControl:2") -and $descriptionText.Contains("urn:schemas-upnp-org:service:ConnectionManager:2")) { "OK" } else { "WARN" })
    Write-Check "Microsoft registrar" $(if ($descriptionText.Contains("urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1")) { "OK" } else { "WARN" })
    Write-Check "Icon metadata" $(if ($descriptionText.Contains("/dlna/icon.png") -and $descriptionText.Contains("/dlna/icon-120.png")) { "OK" } else { "WARN" })

    try {
      $iconUrl = Resolve-UPnPUrl $base "/dlna/icon.png"
      $icon = Invoke-WebRequest -UseBasicParsing -Method Head -TimeoutSec 10 -Uri $iconUrl
      Write-Check "Icon HTTP" $(if ($icon.Headers["Content-Type"] -match "image/png") { "OK" } else { "WARN" }) ("status={0}; type={1}" -f $icon.StatusCode, $icon.Headers["Content-Type"])
    } catch {
      Write-Check "Icon HTTP" "WARN" $_.Exception.Message
    }
    try {
      $largeIconUrl = Resolve-UPnPUrl $base "/dlna/icon-120.png"
      $largeIcon = Invoke-WebRequest -UseBasicParsing -Method Head -TimeoutSec 10 -Uri $largeIconUrl
      Write-Check "Icon 120 HTTP" $(if ($largeIcon.Headers["Content-Type"] -match "image/png") { "OK" } else { "WARN" }) ("status={0}; type={1}" -f $largeIcon.StatusCode, $largeIcon.Headers["Content-Type"])
    } catch {
      Write-Check "Icon 120 HTTP" "WARN" $_.Exception.Message
    }

    try {
      $cmScpdUrl = Resolve-UPnPUrl $base "/dlna/connectionmanager.xml"
      $cmScpd = Invoke-WebRequest -UseBasicParsing -TimeoutSec 10 -Uri $cmScpdUrl
      Write-Check "ConnectionManager SCPD" "OK" ("status={0}; bytes={1}" -f $cmScpd.StatusCode, ([string]$cmScpd.Content).Length)
    } catch {
      Write-Check "ConnectionManager SCPD" "FAIL" $_.Exception.Message
    }

    try {
      $cmControlUrl = Resolve-UPnPUrl $base "/dlna/control/connectionmanager"
      $soap = "<?xml version=`"1.0`" encoding=`"utf-8`"?><s:Envelope xmlns:s=`"http://schemas.xmlsoap.org/soap/envelope/`"><s:Body><u:GetProtocolInfo xmlns:u=`"urn:schemas-upnp-org:service:ConnectionManager:1`"></u:GetProtocolInfo></s:Body></s:Envelope>"
      $protocol = Invoke-WebRequest -UseBasicParsing -Method Post -TimeoutSec 10 -Uri $cmControlUrl -Headers @{ SOAPAction = '"urn:schemas-upnp-org:service:ConnectionManager:1#GetProtocolInfo"' } -ContentType 'text/xml; charset="utf-8"' -Body $soap
      $protocolText = [string]$protocol.Content
      Write-Check "GetProtocolInfo" $(if ($protocolText.Contains("video/mp4") -and $protocolText.Contains("DLNA.ORG_PN=AVC_MP4")) { "OK" } else { "WARN" }) ("status={0}; bytes={1}" -f $protocol.StatusCode, $protocolText.Length)
      $soapV2 = "<?xml version=`"1.0`" encoding=`"utf-8`"?><s:Envelope xmlns:s=`"http://schemas.xmlsoap.org/soap/envelope/`"><s:Body><u:GetProtocolInfo xmlns:u=`"urn:schemas-upnp-org:service:ConnectionManager:2`"></u:GetProtocolInfo></s:Body></s:Envelope>"
      $protocolV2 = Invoke-WebRequest -UseBasicParsing -Method Post -TimeoutSec 10 -Uri $cmControlUrl -Headers @{ SOAPAction = '"urn:schemas-upnp-org:service:ConnectionManager:2#GetProtocolInfo"' } -ContentType 'text/xml; charset="utf-8"' -Body $soapV2
      Write-Check "GetProtocolInfo v2 namespace" $(if (([string]$protocolV2.Content).Contains('xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:2"')) { "OK" } else { "WARN" }) ("status={0}" -f $protocolV2.StatusCode)
    } catch {
      Write-Check "GetProtocolInfo" "FAIL" $_.Exception.Message
    }

    try {
      $registrarSCPDUrl = Resolve-UPnPUrl $base "/dlna/x-ms-mediareceiverregistrar.xml"
      $registrarSCPD = Invoke-WebRequest -UseBasicParsing -TimeoutSec 10 -Uri $registrarSCPDUrl
      $registrarText = [string]$registrarSCPD.Content
      Write-Check "Registrar SCPD" $(if ($registrarText.Contains("IsAuthorized") -and $registrarText.Contains("RegisterDevice")) { "OK" } else { "WARN" }) ("status={0}; bytes={1}" -f $registrarSCPD.StatusCode, $registrarText.Length)

      $registrarControlUrl = Resolve-UPnPUrl $base "/dlna/control/x-ms-mediareceiverregistrar"
      $registrarSoap = "<?xml version=`"1.0`" encoding=`"utf-8`"?><s:Envelope xmlns:s=`"http://schemas.xmlsoap.org/soap/envelope/`"><s:Body><u:IsAuthorized xmlns:u=`"urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1`"><DeviceID>probe</DeviceID></u:IsAuthorized></s:Body></s:Envelope>"
      $authorized = Invoke-WebRequest -UseBasicParsing -Method Post -TimeoutSec 10 -Uri $registrarControlUrl -Headers @{ SOAPAction = '"urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1#IsAuthorized"' } -ContentType 'text/xml; charset="utf-8"' -Body $registrarSoap
      Write-Check "Registrar IsAuthorized" $(if (([string]$authorized.Content).Contains("<Result>1</Result>")) { "OK" } else { "WARN" }) ("status={0}" -f $authorized.StatusCode)
    } catch {
      Write-Check "Registrar" "WARN" $_.Exception.Message
    }
  } catch {
    Write-Check "Description HTTP" "FAIL" $_.Exception.Message
  }
}

Write-Section "Probe setup"
$local = Resolve-LocalIPv4 $LocalAddress
Write-Check "Local IPv4" "OK" $local.ToString()
Write-Check "Targets" "OK" ($Targets -join "; ")
if ($BaseUrl) {
  Write-Check "Direct BaseUrl" "OK" $BaseUrl
} else {
  Write-Check "Direct BaseUrl" "INFO" "not set; HTTP validation will use SSDP LOCATION responses only"
}

Write-Section "SSDP M-SEARCH"
$responses = @(Invoke-MSearch -Address $local -SearchTargets $Targets -WaitSeconds $Seconds -DiscoverMx $Mx)
$unique = @($responses | Sort-Object Remote, ST, USN, Location -Unique)
if ($unique.Count -gt 0) {
  $caatv = @($unique | Where-Object { $_.IsCAATV })
  Write-Check "Responses" "OK" ("{0} unique response(s), {1} CAATV-marked" -f $unique.Count, $caatv.Count)
  $rendererV2 = @($unique | Where-Object { $_.IsCAATV -and $_.ST -eq "urn:schemas-upnp-org:device:MediaRenderer:2" })
  $transportV2 = @($unique | Where-Object { $_.IsCAATV -and $_.ST -eq "urn:schemas-upnp-org:service:AVTransport:2" })
  Write-Check "MediaRenderer v2 ST" $(if ($rendererV2.Count -gt 0) { "OK" } else { "WARN" }) ("{0} matching response(s)" -f $rendererV2.Count)
  Write-Check "AVTransport v2 ST" $(if ($transportV2.Count -gt 0) { "OK" } else { "WARN" }) ("{0} matching response(s)" -f $transportV2.Count)
  $unique | Select-Object Remote, IsCAATV, ST, Location, Server, DLNADOC, USN | Format-Table -AutoSize
} else {
  Write-Check "Responses" "WARN" "no matching SSDP response received. Run this from another LAN machine near the TV/control point, or pass -BaseUrl for direct HTTP checks."
}

if (-not $SkipHTTP) {
  $candidateLocations = @(
    $unique |
      Where-Object {
        $_.Location -and (
          $_.Location -match "(?i)/dlna/description\.xml" -or
          $_.ST -match "MediaRenderer|X_MS_MediaReceiverRegistrar"
        ) -and $_.Location -notmatch "(?i)/dial/description\.xml"
      } |
      Select-Object -ExpandProperty Location -Unique
  )
  foreach ($location in $candidateLocations) {
    Invoke-CAATVHTTPValidation -InputUrl $location -Label ("HTTP validation from SSDP LOCATION: {0}" -f $location)
  }
  if ($BaseUrl) {
    Invoke-CAATVHTTPValidation -InputUrl $BaseUrl -Label ("HTTP validation from BaseUrl: {0}" -f $BaseUrl)
  } elseif ($candidateLocations.Count -eq 0) {
    Write-Section "HTTP validation"
    Write-Check "Skipped" "INFO" "no SSDP LOCATION was available and -BaseUrl was not supplied"
  }
} else {
  Write-Section "HTTP validation"
  Write-Check "Skipped" "INFO" "-SkipHTTP was set"
}

if ($script:FailureCount -gt 0) {
  exit 1
}
exit 0
