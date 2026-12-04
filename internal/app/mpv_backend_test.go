package app

import (
	"bufio"
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMPVNextCastDoesNotReusePreviousReceiver(t *testing.T) {
	now := time.Now()
	for _, active := range []bool{true, false} {
		if !shouldLaunchCastReceiver(CastStatus{Backend: "mpv", Active: active, ReceiverUpdatedAt: now}, now) {
			t.Fatal("new mpv session must launch despite a fresh previous heartbeat")
		}
	}
	if shouldLaunchCastReceiver(CastStatus{Backend: "html5", Active: true, ReceiverUpdatedAt: now}, now) {
		t.Fatal("HTML5 should reuse its live polling receiver")
	}
}

func TestMPVArgumentsCarryFCastPlaybackOptions(t *testing.T) {
	volume := 0.42
	speed := 1.25
	args := mpvArguments(`\\.\pipe\caatv-test`, mpvPlayOptions{
		URL:           "https://example.com/video.m3u8",
		StartTime:     12.5,
		Volume:        &volume,
		Speed:         &speed,
		AudioDeviceID: `{0.0.0.00000000}.{01234567-89AB-CDEF-0123-456789ABCDEF}`,
		Headers: map[string]string{
			"Referer":    "https://example.com/",
			"User-Agent": "CAATV Test",
		},
	})
	joined := strings.Join(args, "\n")
	for _, expected := range []string{
		"--input-ipc-server=\\\\.\\pipe\\caatv-test",
		"--fullscreen=yes",
		"--keep-open=yes",
		"--start=12.500",
		"--volume=42.00",
		"--speed=1.250",
		"--audio-device=wasapi/{01234567-89ab-cdef-0123-456789abcdef}",
		"Referer: https://example.com/",
		"User-Agent: CAATV Test",
		"https://example.com/video.m3u8",
	} {
		if !strings.Contains(joined, expected) {
			t.Fatalf("missing %q in args: %v", expected, args)
		}
	}
}

func TestMPVAudioDeviceRejectsUntrustedEndpoint(t *testing.T) {
	for _, value := range []string{"", "speaker", "{not-a-guid}", "{01234567-89ab-cdef-0123-456789abcdef}\n--script=bad"} {
		if got := mpvAudioDeviceName(value); got != "" {
			t.Fatalf("mpvAudioDeviceName(%q) = %q", value, got)
		}
	}
}

func TestMPVExitDistinguishesFailureFromUserClose(t *testing.T) {
	ended := mpvProcessReceiverUpdate("session-1", nil)
	if ended.Status != "stopped" || ended.Error != "" {
		t.Fatalf("window close must not masquerade as EOF: %+v", ended)
	}
	failed := mpvProcessReceiverUpdate("session-2", errors.New("exit status 2"))
	if failed.Status != "error" || !strings.Contains(failed.Error, "异常退出") || !strings.Contains(failed.Error, "exit status 2") {
		t.Fatalf("non-zero exit should be a playback failure: %+v", failed)
	}
}

// Exercise real player IPC without opening a window or changing speaker volume.
func TestMPVGainOverIPC(t *testing.T) {
	if os.Getenv("CAATV_TEST_MPV_GAIN") != "1" {
		t.Skip("set CAATV_TEST_MPV_GAIN=1 to exercise installed mpv")
	}
	path := discoverMPVPath()
	if path == "" {
		t.Fatal("mpv unavailable")
	}
	id := strconv.FormatInt(time.Now().UnixNano(), 10)
	address := mpvIPCPath(id)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--no-config", "--idle=yes", "--vo=null", "--ao=null", "--no-terminal", "--input-ipc-server="+address)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	var conn net.Conn
	var err error
	for ctx.Err() == nil {
		conn, err = dialMPVIPC(ctx, address)
		if err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if conn == nil {
		t.Fatal(err)
	}
	defer conn.Close()
	a := newCastTestApp(t)
	a.mpv = &mpvBackend{sessionID: id, conn: conn, reader: bufio.NewReader(conn), app: a}
	a.castSession = CastStatus{Active: true, ID: id, Backend: "mpv", Status: "paused"}
	handler := a.Routes()
	set := func(target string, gain float64) int {
		return doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{"action": "set_gain", "targetId": target, "value": gain}).Code
	}
	for _, gain := range []float64{1.25, 1.5, 2, 1} {
		if set(id, gain) != http.StatusOK {
			t.Fatal("gain rejected", gain)
		}
		db, ok := a.mpv.propertyNumber("volume-gain")
		if !ok || math.Abs(db-20*math.Log10(gain)) > 0.001 || a.castSession.AudioGain != gain || a.castSession.Status != "paused" {
			t.Fatalf("gain %v, mpv %v dB, session %+v", gain, db, a.castSession)
		}
	}
	if set("previous-session", 2) == http.StatusOK || set(id, 3) == http.StatusOK {
		t.Fatal("accepted stale or out-of-range gain")
	}
	if db, _ := a.mpv.propertyNumber("volume-gain"); db != 0 {
		t.Fatalf("rejected command changed gain to %v", db)
	}
}
