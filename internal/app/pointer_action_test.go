package app

import (
	"net/http"
	"testing"
)

func TestPointerActionEndpointExecutesClickFallback(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	for _, payload := range []map[string]any{
		{"type": "pointer", "action": "click", "button": "left"},
		{"type": "pointer", "action": "double_click", "button": "left"},
	} {
		rec := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, payload)
		if rec.Code != http.StatusOK {
			t.Fatalf("pointer action status=%d body=%s", rec.Code, rec.Body.String())
		}
	}

	executor.assertCalls(t, []string{"click:left", "double:left"})
}

func TestPointerActionEndpointRejectsUnknownPointerAction(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	rec := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":   "pointer",
		"action": "pinch",
		"button": "left",
	})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status=%d body=%s", rec.Code, rec.Body.String())
	}
	executor.assertCalls(t, nil)
}

func TestPointerActionEndpointLocatesCursorWithHorizontalShake(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	rec := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type": "pointer", "action": "locate",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("locate status=%d body=%s", rec.Code, rec.Body.String())
	}
	executor.assertCalls(t, []string{"move", "move", "move", "move", "move", "move"})
}
