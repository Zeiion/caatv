package app

import (
	"net/http"
	"path/filepath"
	"testing"

	"caatv/internal/store"
)

func TestHostCanRenameAndRemovePairedDevice(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	device, err := application.store.PairDevice("Old Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	if !application.acquireControl(device.Token, device.Label) {
		t.Fatal("expected device to acquire control")
	}

	hostBefore := doJSONTestRequest(t, handler, http.MethodGet, "/api/host", "", nil)
	if hostBefore.Code != http.StatusOK {
		t.Fatalf("host before status=%d body=%s", hostBefore.Code, hostBefore.Body.String())
	}
	var before hostResponse
	decodeCastTestJSON(t, hostBefore.Body, &before)
	if len(before.PairedDevices) != 1 || before.PairedDevices[0].ID == "" || !before.PairedDevices[0].Active {
		t.Fatalf("unexpected paired devices before rename: %+v", before.PairedDevices)
	}
	deviceID := before.PairedDevices[0].ID

	rename := doJSONTestRequest(t, handler, http.MethodPost, "/api/devices/rename", "", map[string]any{
		"id":    deviceID,
		"label": "Living Room iPhone",
	})
	if rename.Code != http.StatusOK {
		t.Fatalf("rename status=%d body=%s", rename.Code, rename.Body.String())
	}
	if _, activeLabel := application.activeController(); activeLabel != "Living Room iPhone" {
		t.Fatalf("active controller label was not updated: %q", activeLabel)
	}

	renamed, ok := application.store.ValidateToken(device.Token)
	if !ok || renamed.Label != "Living Room iPhone" {
		t.Fatalf("stored device not renamed: %+v ok=%t", renamed, ok)
	}

	remove := doJSONTestRequest(t, handler, http.MethodPost, "/api/devices/delete", "", map[string]any{
		"id": deviceID,
	})
	if remove.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", remove.Code, remove.Body.String())
	}
	if _, ok := application.store.ValidateToken(device.Token); ok {
		t.Fatal("removed paired device token still validates")
	}
	if activeToken, activeLabel := application.activeController(); activeToken != "" || activeLabel != "" {
		t.Fatalf("active controller was not cleared: token=%q label=%q", activeToken, activeLabel)
	}

	action := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type": "key",
		"key":  "enter",
	})
	if action.Code != http.StatusUnauthorized {
		t.Fatalf("removed device still controlled: status=%d body=%s", action.Code, action.Body.String())
	}
}

func TestPairedDeviceListDoesNotExposeToken(t *testing.T) {
	t.Parallel()

	stateStore, err := store.New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	device, err := stateStore.PairDevice("Secret Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	devices := stateStore.ListPairedDevices()
	if len(devices) != 1 {
		t.Fatalf("expected one device: %+v", devices)
	}
	if devices[0].Token != "" {
		t.Fatalf("paired device token leaked: %+v", devices[0])
	}
	if devices[0].ID == "" || devices[0].ID != store.DeviceID(device.Token) {
		t.Fatalf("paired device id missing: %+v token=%s", devices[0], device.Token)
	}
}
