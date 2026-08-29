[CmdletBinding(SupportsShouldProcess = $true)]
param(
  [string]$BaseUrl = $(if ($env:CAATV_BASE_URL) { $env:CAATV_BASE_URL } else { "http://127.0.0.1:4545" }),
  [string]$Program = "",
  [int]$HttpPort = 0,
  [string]$RulePrefix = "CAATV DLNA",
  [switch]$ForceReplace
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

function Test-IsAdmin {
  $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
  $principal = [Security.Principal.WindowsPrincipal]::new($identity)
  return $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Get-BasePort {
  param([string]$RawUrl, [int]$Fallback)
  if ($Fallback -gt 0) {
    return $Fallback
  }
  try {
    $uri = [Uri]$RawUrl
    if ($uri.Port -gt 0) {
      return $uri.Port
    }
    if ($uri.Scheme -eq "https") {
      return 443
    }
  } catch {
  }
  return 4545
}

function Resolve-CurrentProgram {
  param([string]$ExplicitProgram, [int]$Port)
  if ($ExplicitProgram) {
    $resolved = Resolve-Path -LiteralPath $ExplicitProgram -ErrorAction Stop
    return $resolved.Path
  }
  $candidates = @()
  Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | ForEach-Object {
    try {
      $process = Get-Process -Id $_.OwningProcess -ErrorAction SilentlyContinue
      if ($process -and $process.Path) {
        $candidates += $process.Path
      }
    } catch {
    }
  }
  $caatv = @($candidates | Where-Object { $_ -match "caatv" } | Select-Object -Unique)
  if ($caatv.Count -gt 0) {
    return $caatv[0]
  }
  $unique = @($candidates | Select-Object -Unique)
  if ($unique.Count -gt 0) {
    return $unique[0]
  }
  return ""
}

function Get-RuleProgram {
  param($Rule)
  try {
    $filter = $Rule | Get-NetFirewallApplicationFilter -ErrorAction SilentlyContinue
    if ($filter -and $filter.Program -and $filter.Program -ne "Any") {
      return [Environment]::ExpandEnvironmentVariables($filter.Program)
    }
  } catch {
  }
  return ""
}

function Ensure-CAATVFirewallRule {
  param(
    [string]$DisplayName,
    [string]$Direction,
    [string]$Protocol,
    [int]$LocalPort,
    [int]$RemotePort,
    [string]$ProgramPath,
    [string]$Description,
    [bool]$Replace
  )

  $existing = @(Get-NetFirewallRule -DisplayName $DisplayName -ErrorAction SilentlyContinue)
  $matching = @($existing | Where-Object {
    $_.Enabled -eq "True" -and $_.Action -eq "Allow" -and $_.Direction -eq $Direction -and
      ([string]::Equals((Get-RuleProgram $_), $ProgramPath, [System.StringComparison]::OrdinalIgnoreCase))
  })
  if ($matching.Count -gt 0 -and -not $Replace) {
    Write-Check $DisplayName "OK" "already exists for $ProgramPath"
    return
  }

  if ($existing.Count -gt 0 -and ($Replace -or $matching.Count -eq 0)) {
    if ($PSCmdlet.ShouldProcess($DisplayName, "remove existing CAATV firewall rule(s) before recreating")) {
      $existing | Remove-NetFirewallRule
    }
  }

  $params = @{
    DisplayName = $DisplayName
    Direction = $Direction
    Action = "Allow"
    Program = $ProgramPath
    Protocol = $Protocol
    Profile = @("Private", "Public")
    Description = $Description
  }
  if ($LocalPort -gt 0) {
    $params.LocalPort = $LocalPort
  }
  if ($RemotePort -gt 0) {
    $params.RemotePort = $RemotePort
  }
  if ($PSCmdlet.ShouldProcess($DisplayName, "create firewall allow rule")) {
    New-NetFirewallRule @params | Out-Null
    Write-Check $DisplayName "OK" "created for $ProgramPath"
  }
}

Write-Section "CAATV DLNA firewall"
$port = Get-BasePort -RawUrl $BaseUrl -Fallback $HttpPort
$programPath = Resolve-CurrentProgram -ExplicitProgram $Program -Port $port
if (-not $programPath) {
  Write-Check "Program" "FAIL" "could not find the CAATV process listening on TCP $port; pass -Program explicitly"
  exit 1
}
Write-Check "Program" "OK" $programPath
Write-Check "HTTP port" "OK" $port

if (-not (Get-Command Get-NetFirewallRule -ErrorAction SilentlyContinue)) {
  Write-Check "NetSecurity" "FAIL" "Get-NetFirewallRule is unavailable on this system"
  exit 1
}

if (-not (Test-IsAdmin)) {
  $scriptPath = $MyInvocation.MyCommand.Path
  $escapedProgram = $programPath.Replace("'", "''")
  $escapedScript = $scriptPath.Replace("'", "''")
  Write-Check "Admin" "WARN" "firewall changes require an elevated PowerShell"
  Write-Host ""
  Write-Host "Run as Administrator:"
  Write-Host ("powershell -NoProfile -ExecutionPolicy Bypass -File '{0}' -BaseUrl '{1}' -Program '{2}'" -f $escapedScript, $BaseUrl, $escapedProgram)
  exit 2
}
Write-Check "Admin" "OK" "running elevated"

Ensure-CAATVFirewallRule -DisplayName "$RulePrefix HTTP TCP $port" -Direction Inbound -Protocol TCP -LocalPort $port -RemotePort 0 -ProgramPath $programPath -Description "Allow CAATV DLNA/DIAL HTTP description, SCPD, SOAP, and cast endpoints." -Replace:$ForceReplace
Ensure-CAATVFirewallRule -DisplayName "$RulePrefix FCast TCP 46899" -Direction Inbound -Protocol TCP -LocalPort 46899 -RemotePort 0 -ProgramPath $programPath -Description "Allow FCast senders on the local subnet to connect to the CAATV receiver." -Replace:$ForceReplace
Ensure-CAATVFirewallRule -DisplayName "$RulePrefix SSDP UDP 1900 In" -Direction Inbound -Protocol UDP -LocalPort 1900 -RemotePort 0 -ProgramPath $programPath -Description "Allow CAATV to receive UPnP/DLNA SSDP M-SEARCH multicast on UDP 1900." -Replace:$ForceReplace
Ensure-CAATVFirewallRule -DisplayName "$RulePrefix SSDP UDP 1900 Out" -Direction Outbound -Protocol UDP -LocalPort 0 -RemotePort 1900 -ProgramPath $programPath -Description "Allow CAATV to send UPnP/DLNA SSDP alive and search responses to UDP 1900." -Replace:$ForceReplace
Ensure-CAATVFirewallRule -DisplayName "$RulePrefix mDNS UDP 5353 In" -Direction Inbound -Protocol UDP -LocalPort 5353 -RemotePort 0 -ProgramPath $programPath -Description "Allow CAATV to receive Bonjour, CAATV, and FCast mDNS discovery queries on UDP 5353." -Replace:$ForceReplace
Ensure-CAATVFirewallRule -DisplayName "$RulePrefix mDNS UDP 5353 Out" -Direction Outbound -Protocol UDP -LocalPort 0 -RemotePort 5353 -ProgramPath $programPath -Description "Allow CAATV to advertise Bonjour, CAATV, and FCast services on UDP 5353." -Replace:$ForceReplace

Write-Section "Result"
Get-NetFirewallRule -DisplayName "$RulePrefix*" -ErrorAction SilentlyContinue |
  Select-Object DisplayName, Enabled, Direction, Action, Profile |
  Format-Table -AutoSize
