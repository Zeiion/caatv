package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"sync"
	"testing"

	"caatv/internal/control"
	"caatv/internal/store"
	"caatv/ui"
)

func TestCustomMacroCreateExecuteAndDelete(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name":        "测试宏",
		"description": "Enter + mute",
		"category":    "video",
		"icon":        "T",
		"steps": []map[string]any{
			{"type": "key", "key": "enter"},
			{"type": "media", "action": "mute", "delayMs": 10},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)
	if saved.ID == "" || saved.Confirm {
		t.Fatalf("unexpected saved macro: %+v", saved)
	}
	if saved.Category != "video" {
		t.Fatalf("category was not saved: %+v", saved)
	}
	if got := saved.Steps[1].DelayMS; got != 10 {
		t.Fatalf("delay was not saved: %+v", saved.Steps)
	}

	run := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if run.Code != http.StatusOK {
		t.Fatalf("run status=%d body=%s", run.Code, run.Body.String())
	}
	executor.assertCalls(t, []string{"key:enter", "media:mute"})

	host := doJSONTestRequest(t, handler, http.MethodGet, "/api/host", "", nil)
	if host.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", host.Code, host.Body.String())
	}
	var hostInfo hostResponse
	decodeCastTestJSON(t, host.Body, &hostInfo)
	if !hasMacro(hostInfo.Macros, saved.ID) {
		t.Fatalf("host response did not expose saved macro: %+v", hostInfo.Macros)
	}

	remove := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros/delete", device.Token, map[string]any{
		"id": saved.ID,
	})
	if remove.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", remove.Code, remove.Body.String())
	}
	if _, found := application.store.FindMacro(saved.ID); found {
		t.Fatalf("macro still exists after delete")
	}
}

func TestMacroTextStepSendsPresetText(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "发送文本宏",
		"steps": []map[string]any{
			{"type": "text", "text": "hello from sofa"},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)
	if got := saved.Steps[0].Text; got != "hello from sofa" {
		t.Fatalf("text step was not saved: got %q macro=%+v", got, saved)
	}

	run := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if run.Code != http.StatusOK {
		t.Fatalf("run status=%d body=%s", run.Code, run.Body.String())
	}
	executor.assertCalls(t, []string{"text:hello from sofa"})
}

func TestMacroDangerousStepsRequireConfirmation(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "危险宏",
		"steps": []map[string]any{
			{"type": "system", "action": "shutdown_schedule_60"},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)
	if !saved.Confirm {
		t.Fatalf("dangerous macro was not marked confirm: %+v", saved)
	}

	withoutConfirm := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if withoutConfirm.Code == http.StatusOK {
		t.Fatalf("dangerous macro ran without confirmation")
	}
	executor.assertCalls(t, []string{})

	withConfirm := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
		"confirm":  true,
	})
	if withConfirm.Code != http.StatusOK {
		t.Fatalf("confirmed run status=%d body=%s", withConfirm.Code, withConfirm.Body.String())
	}
	executor.assertCalls(t, []string{"system:shutdown_schedule_60"})
}

func TestMacroDisplayPowerOffRequiresConfirmation(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "关 E1",
		"steps": []map[string]any{
			{"type": "system", "action": "display_power_off_display-1"},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)
	if !saved.Confirm {
		t.Fatalf("display power macro was not marked confirm: %+v", saved)
	}

	withoutConfirm := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if withoutConfirm.Code == http.StatusOK {
		t.Fatalf("display power macro ran without confirmation")
	}
	executor.assertCalls(t, []string{})

	withConfirm := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
		"confirm":  true,
	})
	if withConfirm.Code != http.StatusOK {
		t.Fatalf("confirmed run status=%d body=%s", withConfirm.Code, withConfirm.Body.String())
	}
	executor.assertCalls(t, []string{"system:display_power_off_display-1"})
}

func TestMacroCastControlStep(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	status, err := application.startCast(context.Background(), castStartRequest{
		URL:   "https://example.com/movie.mp4",
		Title: "Movie",
	}, "测试")
	if err != nil {
		t.Fatalf("start cast: %v", err)
	}
	if !status.Active {
		t.Fatalf("cast was not active: %+v", status)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "投屏暂停",
		"steps": []map[string]any{
			{"type": "cast", "action": "play_pause"},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)
	if saved.Confirm || saved.Steps[0].Type != "cast" || saved.Steps[0].Action != "play_pause" {
		t.Fatalf("unexpected cast macro: %+v", saved)
	}

	run := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if run.Code != http.StatusOK {
		t.Fatalf("run status=%d body=%s", run.Code, run.Body.String())
	}
	executor.assertCalls(t, []string{"tv:cast-receiver:f11", "media:play_pause"})
}

func TestMacroCastQueueNextStep(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	if _, err := application.queueCast(castStartRequest{
		URL:   "https://example.com/episode-2.mp4",
		Title: "Episode 2",
	}, "测试"); err != nil {
		t.Fatalf("queue cast: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "播放下一条",
		"steps": []map[string]any{
			{"type": "cast", "action": "queue_next"},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)

	run := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if run.Code != http.StatusOK {
		t.Fatalf("run status=%d body=%s", run.Code, run.Body.String())
	}
	if queue := application.currentCastQueue(); len(queue.Items) != 0 {
		t.Fatalf("queue should be empty after macro next: %+v", queue)
	}
	status := application.currentCastStatus()
	if !status.Active || status.Title != "Episode 2" {
		t.Fatalf("unexpected cast status after macro next: %+v", status)
	}
	executor.assertCalls(t, []string{"tv:cast-receiver:f11"})
}

func TestMacroCastFavoriteStartStep(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	favorites, err := application.store.SaveCastFavorite(store.CastFavoriteItem{
		URL:    "https://example.com/favorite.mp4",
		Title:  "Favorite",
		Source: "投屏收藏",
		Mode:   "media",
	})
	if err != nil {
		t.Fatalf("save favorite: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "投屏收藏",
		"steps": []map[string]any{
			{"type": "cast", "action": "favorite_start", "targetId": favorites[0].ID},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)
	if saved.Steps[0].TargetID != favorites[0].ID {
		t.Fatalf("favorite target was not canonicalized: %+v", saved.Steps[0])
	}

	run := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if run.Code != http.StatusOK {
		t.Fatalf("run status=%d body=%s", run.Code, run.Body.String())
	}
	status := application.currentCastStatus()
	if !status.Active || status.Title != "Favorite" || status.URL != "https://example.com/favorite.mp4" {
		t.Fatalf("unexpected cast status after favorite macro: %+v", status)
	}
	executor.assertCalls(t, []string{"tv:cast-receiver:f11"})
}

func TestMacroCastHistoryQueueStep(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}
	history, err := application.store.RememberCastHistory(store.CastHistoryItem{
		URL:    "https://example.com/recent.mp4",
		Title:  "Recent",
		Source: "最近投屏",
		Mode:   "media",
	})
	if err != nil {
		t.Fatalf("remember history: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "最近加入待播",
		"steps": []map[string]any{
			{"type": "cast", "action": "history_queue", "targetId": history[0].ID},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)

	run := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if run.Code != http.StatusOK {
		t.Fatalf("run status=%d body=%s", run.Code, run.Body.String())
	}
	queue := application.currentCastQueue()
	if len(queue.Items) != 1 || queue.Items[0].Title != "Recent" || queue.Items[0].URL != "https://example.com/recent.mp4" {
		t.Fatalf("unexpected queue after history macro: %+v", queue)
	}
	executor.assertCalls(t, []string{})
}

func TestMacroCanContinueAfterSafeStepFailure(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{failCalls: map[string]error{"media:mute": errors.New("mute unavailable")}}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "失败继续",
		"steps": []map[string]any{
			{"type": "key", "key": "enter"},
			{"type": "media", "action": "mute", "continueOnError": true},
			{"type": "key", "key": "escape"},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)
	if !saved.Steps[1].ContinueOnError {
		t.Fatalf("continueOnError was not saved: %+v", saved.Steps)
	}

	run := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if run.Code != http.StatusOK {
		t.Fatalf("run status=%d body=%s", run.Code, run.Body.String())
	}
	executor.assertCalls(t, []string{"key:enter", "media:mute", "key:escape"})
}

func TestMacroStopsAfterSafeStepFailureByDefault(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{failCalls: map[string]error{"media:mute": errors.New("mute unavailable")}}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "失败中止",
		"steps": []map[string]any{
			{"type": "key", "key": "enter"},
			{"type": "media", "action": "mute"},
			{"type": "key", "key": "escape"},
		},
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var saved store.Macro
	decodeCastTestJSON(t, create.Body, &saved)

	run := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": saved.ID,
	})
	if run.Code == http.StatusOK {
		t.Fatalf("macro should fail when a step fails")
	}
	executor.assertCalls(t, []string{"key:enter", "media:mute"})
}

func TestMacroRejectsDangerousContinueOnError(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/macros", device.Token, map[string]any{
		"name": "危险继续",
		"steps": []map[string]any{
			{"type": "system", "action": "shutdown_schedule_60", "continueOnError": true},
		},
	})
	if create.Code != http.StatusBadRequest {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
}

func TestBuiltinBedtimeMacroCombinesSleepActions(t *testing.T) {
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
	defer application.releaseControl(device.Token)

	macro, found := application.store.FindMacro("macro-bedtime")
	if !found {
		t.Fatal("builtin bedtime macro missing")
	}
	if !application.macroNeedsConfirm(macro) {
		t.Fatalf("bedtime macro should require confirmation: %+v", macro)
	}

	response := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", device.Token, map[string]any{
		"type":     "macro",
		"targetId": "macro-bedtime",
		"confirm":  true,
	})
	if response.Code != http.StatusOK {
		t.Fatalf("bedtime macro status=%d body=%s", response.Code, response.Body.String())
	}
	executor.assertCalls(t, []string{
		"system:brightness_set_25",
		"media:volume_down",
		"media:volume_down",
		"system:shutdown_schedule_1800",
		"system:display_off",
	})
}

func newMacroTestApp(t *testing.T, executor control.Executor) *App {
	t.Helper()
	stateStore, err := store.New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	application, err := New(Options{
		DisableNetworkServices: true,
		Addr:                   "127.0.0.1:4545",
		DeviceName:             "CAATV Macro Test",
		Store:                  stateStore,
		Executor:               executor,
		Logger:                 log.New(io.Discard, "", 0),
		Assets:                 ui.Files,
	})
	if err != nil {
		t.Fatalf("app: %v", err)
	}
	return application
}

func hasMacro(macros []store.Macro, id string) bool {
	for _, macro := range macros {
		if macro.ID == id {
			return true
		}
	}
	return false
}

type recordingExecutor struct {
	mu              sync.Mutex
	calls           []string
	failCalls       map[string]error
	foreground      *control.ForegroundWindowInfo
	mediaSessions   []control.MediaSessionInfo
	mediaSessionErr error
}

func (r *recordingExecutor) Name() string {
	return "recording"
}

func (r *recordingExecutor) Displays(context.Context) ([]control.DisplayInfo, error) {
	return []control.DisplayInfo{{
		ID:         "display-1",
		Index:      1,
		DeviceName: `\\.\DISPLAY1`,
		Name:       "Test Display",
		MonitorID:  `MONITOR\ACME123`,
		Primary:    true,
		Width:      1920,
		Height:     1080,
	}}, nil
}

func (r *recordingExecutor) ScreenPreview(context.Context, string) (control.ScreenPreview, error) {
	return control.ScreenPreview{ContentType: "image/svg+xml", Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)}, nil
}

func (r *recordingExecutor) ForegroundWindow(context.Context) (control.ForegroundWindowInfo, error) {
	if r.foreground != nil {
		return *r.foreground, nil
	}
	return control.ForegroundWindowInfo{Title: "Test - Google Chrome", Process: "chrome.exe", ClassName: "Chrome_WidgetWin_1", PID: 42}, nil
}

func (r *recordingExecutor) FocusWindow(_ context.Context, window control.ForegroundWindowInfo) error {
	call := fmt.Sprintf("focus:%d", window.PID)
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) MoveWindowToDisplay(_ context.Context, window control.ForegroundWindowInfo, target string) error {
	call := fmt.Sprintf("move-window:%d:%s", window.PID, target)
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) MovePointer(context.Context, float64, float64) error {
	r.record("move")
	return r.errFor("move")
}

func (r *recordingExecutor) Click(_ context.Context, button string, double bool) error {
	call := "click:" + button
	if double {
		call = "double:" + button
	}
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) ButtonDown(_ context.Context, button string) error {
	call := "down:" + button
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) ButtonUp(_ context.Context, button string) error {
	call := "up:" + button
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) Scroll(_ context.Context, delta int) error {
	r.record("scroll")
	return r.errFor("scroll")
}

func (r *recordingExecutor) KeyTap(_ context.Context, key string, modifiers []string) error {
	call := "key:" + key
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) SendText(_ context.Context, text string) error {
	call := "text:" + text
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) MediaCommand(_ context.Context, action string) error {
	call := "media:" + action
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) MediaSessions(context.Context) ([]control.MediaSessionInfo, error) {
	return append([]control.MediaSessionInfo(nil), r.mediaSessions...), r.mediaSessionErr
}

func (r *recordingExecutor) ControlMediaSession(_ context.Context, sessionID, action string) error {
	call := "media-session:" + sessionID + ":" + action
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) ControlMediaSessionVolume(_ context.Context, sessionID, action string, value float64) error {
	call := fmt.Sprintf("media-session-volume:%s:%s:%.2f", sessionID, action, value)
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) ControlMediaSessionPosition(_ context.Context, sessionID string, seconds float64) error {
	call := fmt.Sprintf("media-session-position:%s:%.2f", sessionID, seconds)
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) SystemCommand(_ context.Context, action string) error {
	call := "system:" + action
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) Launch(_ context.Context, launcher store.Launcher) error {
	call := "launch:" + launcher.ID
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) StartTVMode(ctx context.Context, launcher store.Launcher, fullscreenKey string) error {
	call := "tv:" + launcher.ID + ":" + fullscreenKey
	r.record(call)
	return r.errFor(call)
}

func (r *recordingExecutor) record(call string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, call)
}

func (r *recordingExecutor) errFor(call string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failCalls == nil {
		return nil
	}
	return r.failCalls[call]
}

func (r *recordingExecutor) assertCalls(t *testing.T, expected []string) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.calls) != len(expected) {
		t.Fatalf("calls=%v expected=%v", r.calls, expected)
	}
	for idx := range expected {
		if r.calls[idx] != expected[idx] {
			t.Fatalf("calls=%v expected=%v", r.calls, expected)
		}
	}
}
