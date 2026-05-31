package app

import (
	"net/http"
	"testing"
)

func TestDisplayIdentifyAllAction(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	rec := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":   "system",
		"action": "display_identify_all",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("identify all status=%d body=%s", rec.Code, rec.Body.String())
	}
	executor.assertCalls(t, []string{"system:display_identify_all"})
}
