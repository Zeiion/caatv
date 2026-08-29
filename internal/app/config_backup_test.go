package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"caatv/internal/store"
)

func TestConfigBackupExportsHostConfigWithoutPairTokens(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	device, err := application.store.PairDevice("Secret Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	launcher, err := application.store.UpsertLauncher(store.Launcher{
		Name:     "Bilibili",
		Kind:     "url",
		Target:   "https://www.bilibili.com",
		Category: "video",
	})
	if err != nil {
		t.Fatalf("save launcher: %v", err)
	}
	if _, err := application.store.UpsertMacro(store.Macro{
		Name: "观影检查",
		Steps: []store.MacroStep{
			{Type: "launcher", TargetID: launcher.ID},
		},
	}); err != nil {
		t.Fatalf("save macro: %v", err)
	}
	if _, err := application.store.UpsertWakeTarget(store.WakeTarget{
		Name:      "Living Room PC",
		MAC:       "AA:BB:CC:DD:EE:FF",
		Broadcast: "255.255.255.255",
		Port:      9,
	}); err != nil {
		t.Fatalf("save wake target: %v", err)
	}
	if _, err := application.store.SaveCastFavorite(store.CastFavoriteItem{
		URL:   "https://example.com/movie.mp4",
		Title: "Movie",
	}); err != nil {
		t.Fatalf("save cast favorite: %v", err)
	}
	if _, err := application.store.SetDisplayAlias("display-2", "客厅电视"); err != nil {
		t.Fatalf("save display alias: %v", err)
	}

	rec := doJSONTestRequest(t, handler, http.MethodGet, "/api/config/backup", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("backup status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, device.Token) || strings.Contains(body, "pairedDevices") {
		t.Fatalf("backup leaked pairing data: %s", body)
	}

	var backup HostConfigBackupResponse
	decodeCastTestJSON(t, rec.Body, &backup)
	if backup.Schema != "caatv.host-config.v1" || backup.Version != 1 {
		t.Fatalf("unexpected backup metadata: %+v", backup)
	}
	if backup.Counts["launchers"] == 0 || backup.Counts["macros"] == 0 || backup.Counts["wakeTargets"] == 0 || backup.Counts["castFavorites"] == 0 || backup.Counts["displayAliases"] == 0 {
		t.Fatalf("backup missing expected config counts: %+v", backup.Counts)
	}
	if backup.DisplayAliases["display-2"] != "客厅电视" {
		t.Fatalf("backup missing display alias: %+v", backup.DisplayAliases)
	}
}

func TestConfigBackupRequiresPairingForRemoteRequests(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/config/backup", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("remote backup without token status=%d body=%s", rec.Code, rec.Body.String())
	}

	postReq := httptest.NewRequest(http.MethodPost, "/api/config/backup", strings.NewReader(`{"schema":"caatv.host-config.v1"}`))
	postReq.RemoteAddr = "203.0.113.10:12345"
	postReq.Header.Set("Content-Type", "application/json")
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusUnauthorized {
		t.Fatalf("remote import without token status=%d body=%s", postRec.Code, postRec.Body.String())
	}
}

func TestConfigBackupImportMergesHostConfigWithoutPairTokens(t *testing.T) {
	t.Parallel()

	source := newCastTestApp(t)
	sourceHandler := source.Routes()
	secretDevice, err := source.store.PairDevice("Secret Phone")
	if err != nil {
		t.Fatalf("pair source device: %v", err)
	}
	launcher, err := source.store.UpsertLauncher(store.Launcher{
		ID:          "living-room-video",
		Name:        "Living Room Video",
		Kind:        "url",
		Target:      "https://example.com/tv",
		Category:    "video",
		Description: "TV entry",
		Fullscreen:  true,
	})
	if err != nil {
		t.Fatalf("save source launcher: %v", err)
	}
	if _, err := source.store.SaveCastFavorite(store.CastFavoriteItem{
		URL:               "https://example.com/favorite.mp4",
		Title:             "Favorite Movie",
		ReceiverDisplayID: "display-2",
	}); err != nil {
		t.Fatalf("save source cast favorite: %v", err)
	}
	favoriteID := store.CastFavoriteID("https://example.com/favorite.mp4")
	if _, err := source.store.RememberCastHistory(store.CastHistoryItem{
		URL:               "https://example.com/history.mp4",
		Title:             "Recent Movie",
		ReceiverDisplayID: "display-2",
	}); err != nil {
		t.Fatalf("save source cast history: %v", err)
	}
	if _, err := source.store.UpsertMacro(store.Macro{
		ID:       "macro-import-movie",
		Name:     "Imported Movie",
		Category: "video",
		Steps: []store.MacroStep{
			{Type: "launcher", TargetID: launcher.ID},
			{Type: "cast", Action: "favorite_start", TargetID: favoriteID},
		},
	}); err != nil {
		t.Fatalf("save source macro: %v", err)
	}
	if _, err := source.store.UpsertWakeTarget(store.WakeTarget{
		ID:        "wake-living-room",
		Name:      "Living Room PC",
		MAC:       "AA:BB:CC:DD:EE:FF",
		Broadcast: "192.168.1.255",
		Port:      9,
	}); err != nil {
		t.Fatalf("save source wake target: %v", err)
	}
	if _, err := source.store.SetDisplayAlias("display-2", "客厅电视"); err != nil {
		t.Fatalf("save source display alias: %v", err)
	}

	exportRec := doJSONTestRequest(t, sourceHandler, http.MethodGet, "/api/config/backup", "", nil)
	if exportRec.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", exportRec.Code, exportRec.Body.String())
	}
	var backup HostConfigBackupResponse
	decodeCastTestJSON(t, exportRec.Body, &backup)

	target := newCastTestApp(t)
	targetHandler := target.Routes()
	target.browserAutomationMu.Lock()
	target.browserAutomationState["page-before-import"] = "old-rule"
	target.browserRuleOverrides["page-before-import"] = browserPlaybackRuleOverride{
		PageID:    "page-before-import",
		URL:       "https://www.bilibili.com/video/BV1old",
		Site:      "bilibili.com",
		UpdatedAt: time.Now(),
	}
	target.browserAutomationMu.Unlock()
	existingTargetDevice, err := target.store.PairDevice("Target Phone")
	if err != nil {
		t.Fatalf("pair target device: %v", err)
	}
	dryRunRec := doJSONTestRequest(t, targetHandler, http.MethodPost, "/api/config/backup?dryRun=1", "", backup)
	if dryRunRec.Code != http.StatusOK {
		t.Fatalf("dry run status=%d body=%s", dryRunRec.Code, dryRunRec.Body.String())
	}
	var dryRun HostConfigImportResponse
	decodeCastTestJSON(t, dryRunRec.Body, &dryRun)
	if !dryRun.OK || !dryRun.DryRun || dryRun.Imported.Launchers == 0 || dryRun.Imported.Macros == 0 || dryRun.Imported.WakeTargets == 0 || dryRun.Imported.CastFavorites == 0 || dryRun.Imported.CastHistory == 0 || dryRun.Imported.DisplayAliases == 0 {
		t.Fatalf("unexpected dry run response: %+v", dryRun)
	}
	if _, ok := target.store.FindLauncher(launcher.ID); ok {
		t.Fatalf("dry run should not import launcher")
	}
	if aliases := target.store.DisplayAliases(); aliases["display-2"] != "" {
		t.Fatalf("dry run should not import display alias: %+v", aliases)
	}
	importRec := doJSONTestRequest(t, targetHandler, http.MethodPost, "/api/config/backup", "", backup)
	if importRec.Code != http.StatusOK {
		t.Fatalf("import status=%d body=%s", importRec.Code, importRec.Body.String())
	}
	var response HostConfigImportResponse
	decodeCastTestJSON(t, importRec.Body, &response)
	if !response.OK || response.Imported.Launchers == 0 || response.Imported.Macros == 0 || response.Imported.WakeTargets == 0 || response.Imported.CastFavorites == 0 || response.Imported.CastHistory == 0 || response.Imported.DisplayAliases == 0 {
		t.Fatalf("unexpected import response: %+v", response)
	}
	target.browserAutomationMu.Lock()
	if len(target.browserAutomationState) != 0 || len(target.browserRuleOverrides) != 0 {
		target.browserAutomationMu.Unlock()
		t.Fatalf("import should clear playback rule runtime state")
	}
	target.browserAutomationMu.Unlock()

	if _, ok := target.store.FindLauncher(launcher.ID); !ok {
		t.Fatalf("imported launcher missing")
	}
	if _, ok := target.store.FindMacro("macro-import-movie"); !ok {
		t.Fatalf("imported macro missing")
	}
	if _, ok := target.store.FindWakeTarget("wake-living-room"); !ok {
		t.Fatalf("imported wake target missing")
	}
	if _, ok := target.store.FindCastFavorite(favoriteID); !ok {
		t.Fatalf("imported cast favorite missing")
	}
	if _, ok := target.store.FindCastHistory(store.CastHistoryID("https://example.com/history.mp4")); !ok {
		t.Fatalf("imported cast history missing")
	}
	if aliases := target.store.DisplayAliases(); aliases["display-2"] != "客厅电视" {
		t.Fatalf("imported display alias missing: %+v", aliases)
	}
	targetDevices := target.store.ListPairedDevices()
	if len(targetDevices) != 1 || targetDevices[0].ID != existingTargetDevice.ID {
		t.Fatalf("import should preserve target pairing only: %+v", targetDevices)
	}
	targetState := doJSONTestRequest(t, targetHandler, http.MethodGet, "/api/config/backup", "", nil)
	if strings.Contains(targetState.Body.String(), secretDevice.Token) {
		t.Fatalf("import leaked source pairing token")
	}
}
