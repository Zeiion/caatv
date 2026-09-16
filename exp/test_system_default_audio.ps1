param(
    [string]$SourcePath = (Join-Path $PSScriptRoot "..\internal\control\audio_routing_windows.go")
)

$ErrorActionPreference = "Stop"
$source = [IO.File]::ReadAllText((Resolve-Path $SourcePath))
$match = [regex]::Match(
    $source,
    '(?s)const audioRoutingPowerShellPrelude = `(?<script>.*?)`\r?\n\r?\nconst listAudioRoutingPowerShell'
)
if (-not $match.Success) {
    throw "Could not extract audioRoutingPowerShellPrelude from $SourcePath"
}

Invoke-Expression $match.Groups['script'].Value
$before = [CAATV.AudioRouting.AudioRouter]::List()
if ($before.Devices.Count -lt 2) {
    [pscustomobject]@{
        status = "skipped"
        reason = "At least two active render endpoints are required"
        devices = $before.Devices.Count
    } | ConvertTo-Json -Compress
    exit 0
}

$original = @($before.Devices | Where-Object Default)[0]
$originalConsole = @($before.Devices | Where-Object Console)[0]
$originalCommunications = @($before.Devices | Where-Object Communications)[0]
$target = @($before.Devices | Where-Object { -not $_.Default })[0]
if (-not $original -or -not $target) {
    throw "Could not identify the current and alternate render endpoints"
}

$startedAt = Get-Date
try {
    [CAATV.AudioRouting.AudioRouter]::SetDefault($target.Id)
    Start-Sleep -Milliseconds 350
    $after = [CAATV.AudioRouting.AudioRouter]::List()
    $selected = @($after.Devices | Where-Object { $_.Id -eq $target.Id })[0]
    if (-not $selected.Console -or -not $selected.Default -or -not $selected.Communications) {
        throw "Target did not become the console, multimedia and communications default endpoint"
    }
    [pscustomobject]@{
        status = "passed"
        original = $original.Name
        target = $target.Name
        consoleDefault = $selected.Console
        multimediaDefault = $selected.Default
        communicationsDefault = $selected.Communications
        elapsedMs = [math]::Round(((Get-Date) - $startedAt).TotalMilliseconds)
    } | ConvertTo-Json -Compress
}
finally {
    if ($originalConsole) { [CAATV.AudioRouting.AudioRouter]::SetDefaultForRole($originalConsole.Id, 0) }
    [CAATV.AudioRouting.AudioRouter]::SetDefaultForRole($original.Id, 1)
    if ($originalCommunications) { [CAATV.AudioRouting.AudioRouter]::SetDefaultForRole($originalCommunications.Id, 2) }
    Start-Sleep -Milliseconds 350
    $restored = [CAATV.AudioRouting.AudioRouter]::List()
    $restoredDevice = @($restored.Devices | Where-Object { $_.Id -eq $original.Id })[0]
    $consoleRestored = -not $originalConsole -or @($restored.Devices | Where-Object { $_.Id -eq $originalConsole.Id })[0].Console
    $communicationsRestored = -not $originalCommunications -or @($restored.Devices | Where-Object { $_.Id -eq $originalCommunications.Id })[0].Communications
    if (-not $restoredDevice.Default -or -not $consoleRestored -or -not $communicationsRestored) {
        Write-Error "Original default endpoints were not restored for all roles"
    }
}
