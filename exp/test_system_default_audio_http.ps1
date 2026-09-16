param(
    [string]$BaseUrl = "http://127.0.0.1:4551"
)

$ErrorActionPreference = "Stop"
$base = $BaseUrl.TrimEnd('/')
$before = Invoke-RestMethod "$base/api/host" -TimeoutSec 20
$devices = @($before.audioRouting.devices)
if ($devices.Count -lt 2) {
    [pscustomobject]@{ status = "skipped"; reason = "Requires two active output devices" } | ConvertTo-Json -Compress
    exit 0
}
$original = @($devices | Where-Object default)[0]
$target = @($devices | Where-Object { -not $_.default })[0]
if (-not $original.console -or -not $original.communications) {
    [pscustomobject]@{ status = "skipped"; reason = "Original console, multimedia, and communications defaults differ" } | ConvertTo-Json -Compress
    exit 0
}

function Set-DefaultAudio([string]$deviceId) {
    $body = @{ type = "audio_default"; text = $deviceId } | ConvertTo-Json -Compress
    Invoke-RestMethod "$base/api/host/action" -Method Post -Body $body -ContentType 'application/json; charset=utf-8' -TimeoutSec 20 | Out-Null
}

function Read-AudioDevice([string]$deviceId) {
    $info = Invoke-RestMethod "$base/api/host" -TimeoutSec 20
    return @($info.audioRouting.devices | Where-Object { $_.id -eq $deviceId })[0]
}

$started = Get-Date
try {
    Set-DefaultAudio $target.id
    $selected = Read-AudioDevice $target.id
    if (-not $selected.console -or -not $selected.default -or -not $selected.communications) {
        throw "HTTP action did not update all three Windows default audio roles"
    }
    [pscustomobject]@{
        status = "passed"
        original = $original.name
        target = $target.name
        roles = "console,multimedia,communications"
        elapsedMs = [math]::Round(((Get-Date) - $started).TotalMilliseconds)
    } | ConvertTo-Json -Compress
}
finally {
    Set-DefaultAudio $original.id
    $restored = Read-AudioDevice $original.id
    if (-not $restored.console -or -not $restored.default -or -not $restored.communications) {
        Write-Error "Original default audio device was not restored"
    }
}
