package app

import (
	"net/http"
	"strings"
	"testing"

	"caatv/internal/store"
)

func TestLauncherManagementSavesAndDeletesCustomLauncher(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	save := doCastTestRequest(t, handler, http.MethodPost, "/api/launchers", map[string]any{
		"name":        "Acme Video",
		"kind":        "url",
		"target":      "https://video.example.com/watch",
		"category":    "video",
		"description": "测试入口",
		"fullscreen":  true,
	})
	if save.Code != http.StatusCreated {
		t.Fatalf("save status=%d body=%s", save.Code, save.Body.String())
	}
	if !strings.Contains(save.Body.String(), "Acme Video") {
		t.Fatalf("save response missing launcher: %s", save.Body.String())
	}

	launchers := application.store.Launchers()
	var savedID string
	for _, launcher := range launchers {
		if launcher.Name == "Acme Video" {
			savedID = launcher.ID
			if launcher.Kind != "url" || launcher.Target != "https://video.example.com/watch" || !launcher.Fullscreen {
				t.Fatalf("unexpected launcher: %+v", launcher)
			}
		}
	}
	if savedID == "" {
		t.Fatalf("saved launcher not found: %+v", launchers)
	}
	if !hasTVProfileForLauncher(application.store.TVProfiles(), savedID) {
		t.Fatalf("fullscreen launcher did not create TV profile: %+v", application.store.TVProfiles())
	}

	remove := doCastTestRequest(t, handler, http.MethodPost, "/api/launchers/delete", map[string]any{"id": savedID})
	if remove.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", remove.Code, remove.Body.String())
	}
	if _, found := application.store.FindLauncher(savedID); found {
		t.Fatalf("launcher still exists after delete")
	}
	if hasTVProfileForLauncher(application.store.TVProfiles(), savedID) {
		t.Fatalf("TV profile still exists after launcher delete")
	}
}

func TestLauncherManagementRejectsInvalidURL(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	save := doCastTestRequest(t, handler, http.MethodPost, "/api/launchers", map[string]any{
		"name":   "Broken",
		"kind":   "url",
		"target": "javascript:alert(1)",
	})
	if save.Code != http.StatusBadRequest {
		t.Fatalf("save status=%d body=%s", save.Code, save.Body.String())
	}
}

func TestLauncherManagementReordersLaunchers(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	save := doCastTestRequest(t, handler, http.MethodPost, "/api/launchers", map[string]any{
		"name":   "Late Entry",
		"kind":   "url",
		"target": "https://late.example.com",
	})
	if save.Code != http.StatusCreated {
		t.Fatalf("save status=%d body=%s", save.Code, save.Body.String())
	}

	var lateID string
	for _, launcher := range application.store.Launchers() {
		if launcher.Name == "Late Entry" {
			lateID = launcher.ID
			break
		}
	}
	if lateID == "" {
		t.Fatalf("saved launcher not found")
	}

	reorder := doCastTestRequest(t, handler, http.MethodPost, "/api/launchers/reorder", map[string]any{
		"ids": []string{lateID, "bilibili", "youtube", "netflix", "browser-home"},
	})
	if reorder.Code != http.StatusOK {
		t.Fatalf("reorder status=%d body=%s", reorder.Code, reorder.Body.String())
	}
	launchers := application.store.Launchers()
	if launchers[0].ID != lateID {
		t.Fatalf("launcher order was not persisted: %+v", launchers)
	}
	if launchers[0].Order >= launchers[1].Order {
		t.Fatalf("unexpected order values: %+v", launchers[:2])
	}
}

func TestLauncherManagementRejectsUnknownReorderID(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	reorder := doCastTestRequest(t, handler, http.MethodPost, "/api/launchers/reorder", map[string]any{
		"ids": []string{"missing-launcher"},
	})
	if reorder.Code != http.StatusBadRequest {
		t.Fatalf("reorder status=%d body=%s", reorder.Code, reorder.Body.String())
	}
}

func TestLauncherManagementDisablesTVProfileWhenFullscreenIsOff(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	save := doCastTestRequest(t, handler, http.MethodPost, "/api/launchers", map[string]any{
		"name":       "Bilibili",
		"kind":       "url",
		"target":     "https://www.bilibili.com",
		"category":   "video",
		"fullscreen": false,
		"id":         "bilibili",
	})
	if save.Code != http.StatusCreated {
		t.Fatalf("save status=%d body=%s", save.Code, save.Body.String())
	}
	if hasTVProfileForLauncher(application.store.TVProfiles(), "bilibili") {
		t.Fatalf("TV profile should be removed when fullscreen is disabled: %+v", application.store.TVProfiles())
	}
}

func hasTVProfileForLauncher(profiles []store.TVProfile, launcherID string) bool {
	for _, profile := range profiles {
		if profile.LauncherID == launcherID {
			return true
		}
	}
	return false
}
