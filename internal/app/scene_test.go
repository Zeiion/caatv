package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"caatv/internal/control"
)

func TestInferSceneSuggestion(t *testing.T) {
	tests := []struct {
		name    string
		window  control.ForegroundWindowInfo
		wantID  string
		wantTab string
	}{
		{
			name:    "video website in browser",
			window:  control.ForegroundWindowInfo{Title: "Some Video - Bilibili - Google Chrome", Process: "chrome.exe"},
			wantID:  "video_web",
			wantTab: "media",
		},
		{
			name:    "generic browser",
			window:  control.ForegroundWindowInfo{Title: "Docs - Google Chrome", Process: "chrome.exe"},
			wantID:  "browser",
			wantTab: "browser",
		},
		{
			name:    "native player",
			window:  control.ForegroundWindowInfo{Title: "Movie.mkv", Process: "vlc.exe"},
			wantID:  "player",
			wantTab: "media",
		},
		{
			name:    "desktop",
			window:  control.ForegroundWindowInfo{ClassName: "Progman", Process: "explorer.exe"},
			wantID:  "desktop",
			wantTab: "keyboard",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := inferSceneSuggestion(tt.window)
			if got == nil {
				t.Fatal("expected suggestion")
			}
			if got.ID != tt.wantID || got.Tab != tt.wantTab {
				t.Fatalf("suggestion = %+v, want id=%s tab=%s", got, tt.wantID, tt.wantTab)
			}
		})
	}
}

func TestBootstrapExposesSceneSuggestionToPairedDevice(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	rec := doJSONTestRequest(t, handler, http.MethodGet, "/api/bootstrap", device.Token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", rec.Code, rec.Body.String())
	}
	var info bootstrapResponse
	decodeCastTestJSON(t, rec.Body, &info)
	if info.ForegroundWindow.Process != "chrome.exe" {
		t.Fatalf("foreground window not exposed: %+v", info.ForegroundWindow)
	}
	if info.SceneSuggestion == nil || info.SceneSuggestion.Tab != "browser" {
		t.Fatalf("scene suggestion not exposed: %+v", info.SceneSuggestion)
	}
}

func TestEventsEndpointReturnsRecentEvents(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	application.logEvent("OSD 测试事件")

	rec := doJSONTestRequest(t, handler, http.MethodGet, "/api/events", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("events status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Events []Event `json:"events"`
	}
	decodeCastTestJSON(t, rec.Body, &payload)
	if len(payload.Events) == 0 || payload.Events[0].Message != "OSD 测试事件" {
		t.Fatalf("unexpected events payload: %+v", payload.Events)
	}
}

func TestLogsEndpointReturnsRecentLocalLogLines(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	logDir := filepath.Join(application.store.DataDir(), "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatalf("mkdir logs: %v", err)
	}
	logPath := filepath.Join(logDir, "caatv.log")
	content := "[caatv] first\n[caatv] second\n[caatv] third\n"
	if err := os.WriteFile(logPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write log: %v", err)
	}

	rec := doJSONTestRequest(t, handler, http.MethodGet, "/api/logs?limit=2", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("logs status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload LogSnapshot
	decodeCastTestJSON(t, rec.Body, &payload)
	if payload.Path != logPath {
		t.Fatalf("unexpected log path: %s", payload.Path)
	}
	if len(payload.Lines) != 2 || payload.Lines[0] != "[caatv] second" || payload.Lines[1] != "[caatv] third" {
		t.Fatalf("unexpected log lines: %+v", payload.Lines)
	}
}

func TestLogsEndpointRejectsNonLocalRequests(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	req, err := http.NewRequest(http.MethodGet, "/api/logs", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.RemoteAddr = "203.0.113.10:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("logs status=%d body=%s", rec.Code, rec.Body.String())
	}
}
