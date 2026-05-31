package app

import (
	"net/http"
	"testing"
	"time"
)

func TestScheduledRestartRequiresConfirmationAndReportsStatus(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	if !application.acquireControl(device.Token, device.Label) {
		t.Fatal("expected test device to acquire control")
	}
	defer application.releaseControl(device.Token)

	withoutConfirm := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":   "system",
		"action": "restart_schedule_120",
	})
	if withoutConfirm.Code == http.StatusOK {
		t.Fatalf("scheduled restart ran without confirmation")
	}
	executor.assertCalls(t, []string{})

	withConfirm := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":    "system",
		"action":  "restart_schedule_120",
		"confirm": true,
	})
	if withConfirm.Code != http.StatusOK {
		t.Fatalf("confirmed schedule status=%d body=%s", withConfirm.Code, withConfirm.Body.String())
	}
	executor.assertCalls(t, []string{"system:restart_schedule_120"})

	bootstrap := doJSONTestRequest(t, handler, http.MethodGet, "/api/bootstrap", device.Token, nil)
	if bootstrap.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", bootstrap.Code, bootstrap.Body.String())
	}
	var info bootstrapResponse
	decodeCastTestJSON(t, bootstrap.Body, &info)
	scheduled := info.ScheduledShutdown
	if !scheduled.Active || scheduled.Action != "restart" || scheduled.Label != "重启" || scheduled.Seconds != 120 {
		t.Fatalf("unexpected scheduled restart info: %+v", scheduled)
	}
	if scheduled.ShutdownAt.Before(time.Now()) {
		t.Fatalf("scheduled time is not in the future: %+v", scheduled)
	}

	cancel := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":   "system",
		"action": "shutdown_cancel",
	})
	if cancel.Code != http.StatusOK {
		t.Fatalf("cancel status=%d body=%s", cancel.Code, cancel.Body.String())
	}
	current := application.currentScheduledShutdown()
	if current.Active {
		t.Fatalf("schedule not cleared after cancel: %+v", current)
	}
}

func TestRestartScheduleMacroIsDangerous(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "重启宏",
		"steps": []map[string]any{
			{"type": "system", "action": "restart_schedule_60"},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var savedMacro struct {
		Confirm bool `json:"confirm"`
	}
	decodeCastTestJSON(t, create.Body, &savedMacro)
	if !savedMacro.Confirm {
		t.Fatalf("restart schedule macro was not marked confirm")
	}
}
