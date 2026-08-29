//go:build windows

package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"
)

const mediaSessionPowerShellPrelude = `$ErrorActionPreference = "Stop"
$utf8 = New-Object System.Text.UTF8Encoding($false)
[Console]::OutputEncoding = $utf8
$OutputEncoding = $utf8
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$managerType = [Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager, Windows.Media.Control, ContentType=WindowsRuntime]
$asTask = [System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq "AsTask" -and $_.IsGenericMethod -and $_.GetParameters().Count -eq 1 } | Select-Object -First 1
function Await-Operation($operation, [Type]$resultType) {
  $task = $asTask.MakeGenericMethod($resultType).Invoke($null, @($operation))
  $task.Wait()
  return $task.Result
}
$manager = Await-Operation ($managerType::RequestAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager])
`

const listMediaSessionsPowerShell = mediaSessionPowerShellPrelude + coreAudioPowerShellPrelude + `
$current = $manager.GetCurrentSession()
$currentID = if ($null -ne $current) { $current.SourceAppUserModelId } else { "" }
$audioSessions = @([CAATV.CoreAudio]::List())
$result = @()
foreach ($session in $manager.GetSessions()) {
  try {
    $props = Await-Operation ($session.TryGetMediaPropertiesAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties])
    $timeline = $session.GetTimelineProperties()
    $playback = $session.GetPlaybackInfo()
    $controls = $playback.Controls
    $duration = ($timeline.EndTime - $timeline.StartTime).TotalSeconds
    if ($duration -lt 0) { $duration = 0 }
    $position = ($timeline.Position - $timeline.StartTime).TotalSeconds
    if ($position -lt 0) { $position = 0 }
    $audioMatches = @($audioSessions | Where-Object { [CAATV.CoreAudio]::Matches($session.SourceAppUserModelId, [string]$_.ProcessName) })
    $volumeAvailable = $audioMatches.Count -gt 0
    $volume = if ($volumeAvailable) { [math]::Round([double](($audioMatches | Measure-Object -Property Volume -Average).Average), 3) } else { 0 }
    $muted = if ($volumeAvailable) { @($audioMatches | Where-Object { -not $_.Muted }).Count -eq 0 } else { $false }
    $audioProcess = if ($volumeAvailable) { @($audioMatches | Select-Object -ExpandProperty ProcessName -Unique) -join "," } else { "" }
    $result += [pscustomobject]@{
      id = $session.SourceAppUserModelId
      appId = $session.SourceAppUserModelId
      title = [string]$props.Title
      artist = [string]$props.Artist
      albumTitle = [string]$props.AlbumTitle
      status = $playback.PlaybackStatus.ToString().ToLowerInvariant()
      positionSeconds = [math]::Round($position, 3)
      durationSeconds = [math]::Round($duration, 3)
      canPlay = [bool]$controls.IsPlayEnabled
      canPause = [bool]$controls.IsPauseEnabled
      canStop = [bool]$controls.IsStopEnabled
      canNext = [bool]$controls.IsNextEnabled
      canPrevious = [bool]$controls.IsPreviousEnabled
      canSeek = [bool]$controls.IsPlaybackPositionEnabled
      active = ($session.SourceAppUserModelId -eq $currentID)
      volumeAvailable = [bool]$volumeAvailable
      volume = $volume
      muted = [bool]$muted
      audioProcess = $audioProcess
    }
  } catch {
    continue
  }
}
ConvertTo-Json -InputObject ([object[]]$result) -Compress
`

const controlMediaSessionPowerShell = mediaSessionPowerShellPrelude + `
$sessionID = [string]$env:CAATV_MEDIA_SESSION_ID
$action = ([string]$env:CAATV_MEDIA_SESSION_ACTION).ToLowerInvariant()
$session = $manager.GetSessions() | Where-Object { $_.SourceAppUserModelId -eq $sessionID } | Select-Object -First 1
if ($null -eq $session) { throw "media session not found" }
$operation = $null
switch ($action) {
  "play_pause" {
    if ($session.GetPlaybackInfo().PlaybackStatus.ToString() -eq "Playing") { $operation = $session.TryPauseAsync() }
    else { $operation = $session.TryPlayAsync() }
  }
  "play" { $operation = $session.TryPlayAsync() }
  "resume" { $operation = $session.TryPlayAsync() }
  "pause" { $operation = $session.TryPauseAsync() }
  "stop" { $operation = $session.TryStopAsync() }
  "next" { $operation = $session.TrySkipNextAsync() }
  "previous" { $operation = $session.TrySkipPreviousAsync() }
  "seek_back" {
    $timeline = $session.GetTimelineProperties()
    $seconds = [math]::Max(0, $timeline.Position.TotalSeconds - 10)
    $operation = $session.TryChangePlaybackPositionAsync([TimeSpan]::FromSeconds($seconds).Ticks)
  }
  "seek_forward" {
    $timeline = $session.GetTimelineProperties()
    $end = ($timeline.EndTime - $timeline.StartTime).TotalSeconds
    $seconds = $timeline.Position.TotalSeconds + 10
    if ($end -gt 0) { $seconds = [math]::Min($end, $seconds) }
    $operation = $session.TryChangePlaybackPositionAsync([TimeSpan]::FromSeconds($seconds).Ticks)
  }
  "set_position" {
    $controls = $session.GetPlaybackInfo().Controls
    if (-not $controls.IsPlaybackPositionEnabled) { throw "media session does not support seeking" }
    $seconds = [double]::Parse(([string]$env:CAATV_MEDIA_SESSION_POSITION), [Globalization.CultureInfo]::InvariantCulture)
    $seconds = [math]::Max(0, $seconds)
    $timeline = $session.GetTimelineProperties()
    $duration = ($timeline.EndTime - $timeline.StartTime).TotalSeconds
    if ($duration -gt 0) { $seconds = [math]::Min($duration, $seconds) }
    $absoluteSeconds = $timeline.StartTime.TotalSeconds + $seconds
    $operation = $session.TryChangePlaybackPositionAsync([TimeSpan]::FromSeconds($absoluteSeconds).Ticks)
  }
  default { throw "unsupported media session action" }
}
$ok = Await-Operation $operation ([bool])
if (-not $ok) { throw "media session rejected action" }
Write-Output "ok"
`

const controlMediaSessionVolumePowerShell = `$ErrorActionPreference = "Stop"
` + coreAudioPowerShellPrelude + `
$sessionID = [string]$env:CAATV_MEDIA_SESSION_ID
$action = ([string]$env:CAATV_MEDIA_SESSION_ACTION).ToLowerInvariant()
$value = [single]::Parse(([string]$env:CAATV_MEDIA_SESSION_VALUE), [Globalization.CultureInfo]::InvariantCulture)
$count = [CAATV.CoreAudio]::Control($sessionID, $action, $value)
if ($count -lt 1) { throw "matching audio session not found" }
Write-Output "ok"
`

func (w *WindowsExecutor) MediaSessions(ctx context.Context) ([]MediaSessionInfo, error) {
	output, err := runMediaSessionPowerShell(ctx, listMediaSessionsPowerShell, nil)
	if err != nil {
		return nil, err
	}
	output = strings.TrimSpace(output)
	if output == "" {
		return []MediaSessionInfo{}, nil
	}
	var sessions []MediaSessionInfo
	if err := json.Unmarshal([]byte(output), &sessions); err != nil {
		return nil, fmt.Errorf("decode media sessions: %w", err)
	}
	return sessions, nil
}

func (w *WindowsExecutor) ControlMediaSession(ctx context.Context, sessionID, action string) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return errors.New("media session ID is required")
	}
	action = strings.ToLower(strings.TrimSpace(action))
	if !supportedMediaSessionAction(action) {
		return fmt.Errorf("unsupported media session action: %s", action)
	}
	_, err := runMediaSessionPowerShell(ctx, controlMediaSessionPowerShell, map[string]string{
		"CAATV_MEDIA_SESSION_ID":     sessionID,
		"CAATV_MEDIA_SESSION_ACTION": action,
	})
	return err
}

func (w *WindowsExecutor) ControlMediaSessionVolume(ctx context.Context, sessionID, action string, value float64) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return errors.New("media session ID is required")
	}
	action = strings.ToLower(strings.TrimSpace(action))
	if !supportedMediaSessionVolumeAction(action) {
		return fmt.Errorf("unsupported media session volume action: %s", action)
	}
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	_, err := runMediaSessionPowerShell(ctx, controlMediaSessionVolumePowerShell, map[string]string{
		"CAATV_MEDIA_SESSION_ID":     sessionID,
		"CAATV_MEDIA_SESSION_ACTION": action,
		"CAATV_MEDIA_SESSION_VALUE":  fmt.Sprintf("%.4f", value),
	})
	return err
}

func (w *WindowsExecutor) ControlMediaSessionPosition(ctx context.Context, sessionID string, seconds float64) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return errors.New("media session ID is required")
	}
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return errors.New("media session position must be finite")
	}
	if seconds < 0 {
		seconds = 0
	}
	_, err := runMediaSessionPowerShell(ctx, controlMediaSessionPowerShell, map[string]string{
		"CAATV_MEDIA_SESSION_ID":       sessionID,
		"CAATV_MEDIA_SESSION_ACTION":   "set_position",
		"CAATV_MEDIA_SESSION_POSITION": fmt.Sprintf("%.3f", seconds),
	})
	return err
}

func supportedMediaSessionAction(action string) bool {
	switch action {
	case "play_pause", "play", "resume", "pause", "stop", "next", "previous", "seek_back", "seek_forward":
		return true
	default:
		return false
	}
}

func supportedMediaSessionVolumeAction(action string) bool {
	switch action {
	case "set_volume", "toggle_mute", "mute", "unmute":
		return true
	default:
		return false
	}
}

func runMediaSessionPowerShell(ctx context.Context, script string, env map[string]string) (string, error) {
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = os.Environ()
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	output, err := cmd.CombinedOutput()
	text := strings.TrimSpace(strings.TrimPrefix(string(output), "\ufeff"))
	if err != nil {
		return "", fmt.Errorf("media session: %w (%s)", err, text)
	}
	return text, nil
}
