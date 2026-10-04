package app

import (
	"context"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// Opt-in: opens a real mpv window and plays generated silence, without external media.
func TestMPVRealEOFAndUserClose(t *testing.T) {
	if os.Getenv("CAATV_MPV_EOF_TEST") != "1" {
		t.Skip("set CAATV_MPV_EOF_TEST=1 for real mpv")
	}
	path := discoverMPVPath()
	if path == "" {
		t.Fatal("mpv not installed")
	}
	data := make([]byte, 44+8000*2*2)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], 8000)
	binary.LittleEndian.PutUint32(data[28:], 16000)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(len(data)-44))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write(data)
	}))
	defer server.Close()
	a := newCastTestApp(t)
	a.mpv.disabled, a.mpv.path = false, path
	defer a.mpv.Close()
	for _, closeEarly := range []bool{false, false, true} {
		status, err := a.startCast(context.Background(), castStartRequest{URL: server.URL + "/silence.wav", Mode: "media", Source: "哔哩必连"}, "integration")
		if err != nil {
			t.Fatal(err)
		}
		if closeEarly {
			deadline := time.Now().Add(5 * time.Second)
			for !a.mpv.Control("stop", 0) {
				// mpv may close IPC before acknowledging quit.
				if !a.currentCastStatus().Active {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("IPC quit unavailable")
				}
				time.Sleep(25 * time.Millisecond)
			}
		}
		deadline := time.Now().Add(10 * time.Second)
		for a.currentCastStatus().Active && time.Now().Before(deadline) {
			time.Sleep(50 * time.Millisecond)
		}
		got := a.currentCastStatus()
		want := "ended"
		if closeEarly {
			want = "stopped"
		}
		if got.ID != status.ID || got.Active || got.Status != want {
			t.Fatalf("close=%v: %+v", closeEarly, got)
		}
		t.Logf("close=%v status=%s backend=%s", closeEarly, got.Status, got.Backend)
	}
}
