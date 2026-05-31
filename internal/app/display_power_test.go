package app

import (
	"encoding/json"
	"net/http"
	"testing"

	"caatv/internal/control"
)

func TestDisplayPowerTargetActions(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	if !application.acquireControl(device.Token, device.Label) {
		t.Fatal("expected device to acquire control")
	}

	blocked := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":   "system",
		"action": "display_power_off_display-1",
	})
	if blocked.Code == http.StatusOK {
		t.Fatalf("display power off without confirmation status=%d body=%s", blocked.Code, blocked.Body.String())
	}
	executor.assertCalls(t, []string{})

	for _, action := range []string{"display_power_off_display-1", "display_power_on_display-1", "display_brightness_75_display-1"} {
		payload := map[string]any{
			"type":   "system",
			"action": action,
		}
		if action == "display_power_off_display-1" {
			payload["confirm"] = true
		}
		response := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, payload)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status=%d body=%s", action, response.Code, response.Body.String())
		}
	}

	executor.assertCalls(t, []string{
		"system:display_power_off_display-1",
		"system:display_power_on_display-1",
		"system:display_brightness_75_display-1",
	})
}

func TestDisplayProbeReturnsDDCCapabilities(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	response := doCastTestRequest(t, handler, http.MethodPost, "/api/displays/probe", map[string]any{
		"targetId": "display-1",
	})
	if response.Code != http.StatusOK {
		t.Fatalf("probe status=%d body=%s", response.Code, response.Body.String())
	}
	var result struct {
		TargetID         string `json:"targetId"`
		DisplayIndex     int    `json:"displayIndex"`
		PhysicalMonitors int    `json:"physicalMonitors"`
		Supported        bool   `json:"supported"`
		Brightness       struct {
			Supported bool   `json:"supported"`
			Current   uint32 `json:"current"`
			Maximum   uint32 `json:"maximum"`
		} `json:"brightness"`
		Power struct {
			Supported bool `json:"supported"`
		} `json:"power"`
	}
	decodeCastTestJSON(t, response.Body, &result)
	if result.TargetID != "display-1" || result.DisplayIndex != 1 || result.PhysicalMonitors != 1 || !result.Supported {
		t.Fatalf("unexpected probe result: %+v", result)
	}
	if !result.Brightness.Supported || result.Brightness.Current != 50 || result.Brightness.Maximum != 100 || !result.Power.Supported {
		t.Fatalf("unexpected DDC details: %+v", result)
	}
}

func TestDisplayAliasPersistsAndAppearsInBootstrap(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	if !application.acquireControl(device.Token, device.Label) {
		t.Fatal("expected device to acquire control")
	}

	save := doJSONTestRequest(t, handler, http.MethodPost, "/api/displays/alias", device.Token, map[string]any{
		"targetId": "display-1",
		"alias":    "客厅电视",
	})
	if save.Code != http.StatusOK {
		t.Fatalf("save alias status=%d body=%s", save.Code, save.Body.String())
	}
	var savePayload struct {
		DisplayAliases map[string]string `json:"displayAliases"`
		Displays       []struct {
			ID    string `json:"id"`
			Alias string `json:"alias"`
		} `json:"displays"`
	}
	if err := json.Unmarshal(save.Body.Bytes(), &savePayload); err != nil {
		t.Fatalf("decode save response: %v", err)
	}
	if len(savePayload.Displays) != 1 || savePayload.Displays[0].Alias != "客厅电视" {
		t.Fatalf("alias missing from save response: %+v", savePayload.Displays)
	}
	for _, key := range []string{"display-1", `\\.\DISPLAY1`, `MONITOR\ACME123`, "e1", "1"} {
		if savePayload.DisplayAliases[key] != "客厅电视" {
			t.Fatalf("alias key %q missing from save response: %+v", key, savePayload.DisplayAliases)
		}
	}
	if alias := displayAliasFor(control.DisplayInfo{ID: "display-9", Index: 9, DeviceName: `\\.\DISPLAY1`}, savePayload.DisplayAliases); alias != "客厅电视" {
		t.Fatalf("alias did not survive display ordinal change: %q", alias)
	}

	bootstrap := doJSONTestRequest(t, handler, http.MethodGet, "/api/bootstrap", device.Token, nil)
	if bootstrap.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", bootstrap.Code, bootstrap.Body.String())
	}
	var info bootstrapResponse
	decodeCastTestJSON(t, bootstrap.Body, &info)
	if len(info.Displays) != 1 || info.Displays[0].Alias != "客厅电视" {
		t.Fatalf("alias missing from bootstrap: %+v", info.Displays)
	}
	if got := castDisplayLabel(info.Displays[0]); got != "E1 客厅电视" {
		t.Fatalf("cast label did not use alias: %s", got)
	}

	clear := doJSONTestRequest(t, handler, http.MethodPost, "/api/displays/alias", device.Token, map[string]any{
		"targetId": "display-1",
		"alias":    "",
	})
	if clear.Code != http.StatusOK {
		t.Fatalf("clear alias status=%d body=%s", clear.Code, clear.Body.String())
	}
	bootstrap = doJSONTestRequest(t, handler, http.MethodGet, "/api/bootstrap", device.Token, nil)
	if bootstrap.Code != http.StatusOK {
		t.Fatalf("bootstrap after clear status=%d body=%s", bootstrap.Code, bootstrap.Body.String())
	}
	info = bootstrapResponse{}
	decodeCastTestJSON(t, bootstrap.Body, &info)
	if len(info.Displays) != 1 || info.Displays[0].Alias != "" {
		t.Fatalf("alias was not cleared: %+v", info.Displays)
	}
	for key, alias := range application.store.DisplayAliases() {
		if alias != "" {
			t.Fatalf("alias key %q remained after clear: %q", key, alias)
		}
	}
}
