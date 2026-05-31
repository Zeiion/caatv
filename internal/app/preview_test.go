package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPreviewEndpointReturnsImageForPairedDevice(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	response := doPreviewRequest(t, handler, device.Token)
	if response.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", response.Code, response.Body.String())
	}
	if response.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("unexpected content type: %s", response.Header().Get("Content-Type"))
	}
	if response.Body.Len() == 0 {
		t.Fatalf("empty preview body")
	}
}

func TestPreviewEndpointRequiresPairing(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	response := doPreviewRequest(t, handler, "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got status=%d body=%s", response.Code, response.Body.String())
	}
}

func doPreviewRequest(t *testing.T, handler http.Handler, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/preview?display=display-1", nil)
	req.RemoteAddr = "192.168.1.44:12345"
	if token != "" {
		req.Header.Set("X-CAATV-Token", token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
