package app

import (
	"context"
	"errors"
	"testing"
)

func TestWSHeartbeatResponse(t *testing.T) {
	t.Parallel()

	response, ok := wsHeartbeatResponse(wsMessage{Type: "ping"})
	if !ok || response["type"] != "pong" {
		t.Fatalf("expected pong response, got ok=%t response=%+v", ok, response)
	}
	if response, ok := wsHeartbeatResponse(wsMessage{Type: "pointer.move"}); ok || response != nil {
		t.Fatalf("non-heartbeat message should not produce response: ok=%t response=%+v", ok, response)
	}
}

func TestTrackWSPointerButtonOnlyTracksSuccessfulPresses(t *testing.T) {
	t.Parallel()

	pressed := make(map[string]struct{})
	trackWSPointerButton(pressed, wsMessage{Type: "pointer.down", Button: " LEFT "}, nil)
	trackWSPointerButton(pressed, wsMessage{Type: "pointer.down", Button: "left"}, nil)
	trackWSPointerButton(pressed, wsMessage{Type: "pointer.down", Button: "right"}, errors.New("down failed"))
	if _, ok := pressed["left"]; !ok || len(pressed) != 1 {
		t.Fatalf("successful down should be tracked once: %+v", pressed)
	}

	trackWSPointerButton(pressed, wsMessage{Type: "pointer.up", Button: "left"}, errors.New("up failed"))
	if _, ok := pressed["left"]; !ok {
		t.Fatalf("failed up must stay tracked for disconnect cleanup: %+v", pressed)
	}
	trackWSPointerButton(pressed, wsMessage{Type: "pointer.up", Button: "left"}, nil)
	if len(pressed) != 0 {
		t.Fatalf("successful up should clear tracked button: %+v", pressed)
	}
}

func TestReleaseWSPointerButtonsReleasesEachHeldButtonOnce(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	pressed := map[string]struct{}{"right": {}, "left": {}}
	if errs := releaseWSPointerButtons(context.Background(), executor, pressed); len(errs) != 0 {
		t.Fatalf("release errors: %v", errs)
	}
	executor.assertCalls(t, []string{"up:left", "up:right"})
	if len(pressed) != 0 {
		t.Fatalf("successful disconnect cleanup should clear tracked buttons: %+v", pressed)
	}
	if errs := releaseWSPointerButtons(context.Background(), executor, pressed); len(errs) != 0 {
		t.Fatalf("second cleanup errors: %v", errs)
	}
	executor.assertCalls(t, []string{"up:left", "up:right"})
}

func TestReleaseWSPointerButtonsKeepsFailedReleaseForDiagnostics(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{failCalls: map[string]error{"up:left": errors.New("host rejected release")}}
	pressed := map[string]struct{}{"left": {}}
	errs := releaseWSPointerButtons(context.Background(), executor, pressed)
	if len(errs) != 1 || errs[0] == nil {
		t.Fatalf("expected one release error, got %v", errs)
	}
	if _, ok := pressed["left"]; !ok {
		t.Fatal("failed release should remain tracked until connection cleanup exits")
	}
}

func TestApprovedTakeoverRevokesHeldPointerBeforeNewControllerCanAct(t *testing.T) {
	recorder := &recordingExecutor{}
	executor := &blockingPointerReleaseExecutor{
		recordingExecutor: recorder,
		started:           make(chan struct{}),
		allow:             make(chan struct{}),
	}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)
	current, err := application.store.PairDevice("Living Room Phone")
	if err != nil {
		t.Fatalf("pair current: %v", err)
	}
	requester, err := application.store.PairDevice("Bedroom Phone")
	if err != nil {
		t.Fatalf("pair requester: %v", err)
	}
	if !application.acquireControl(current.Token, current.Label) {
		t.Fatal("expected current device to acquire control")
	}
	session := newWSControlSession(nil)
	trackWSPointerButton(session.pressed, wsMessage{Type: "pointer.down", Button: "left"}, nil)
	if !application.registerWSControlSession(current.Token, session) {
		t.Fatal("expected current websocket session to register")
	}
	takeover := application.requestControlTakeover(requester.Token, requester.Label)
	if !takeover.Active || takeover.ID == "" {
		t.Fatalf("expected active takeover request, got %+v", takeover)
	}

	done := make(chan error, 1)
	go func() {
		_, respondErr := application.respondControlTakeover(takeover.ID, true)
		done <- respondErr
	}()
	<-executor.started
	if ok, _ := application.canControl(requester.Token); ok {
		t.Fatal("new controller became active before the held pointer was released")
	}
	close(executor.allow)
	if err := <-done; err != nil {
		t.Fatalf("approve takeover: %v", err)
	}
	if ok, _ := application.canControl(current.Token); ok {
		t.Fatal("old controller retained control after takeover")
	}
	if ok, _ := application.canControl(requester.Token); !ok {
		t.Fatal("new controller did not receive control after pointer release")
	}
	recorder.assertCalls(t, []string{"up:left"})
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.revoked || len(session.pressed) != 0 {
		t.Fatalf("revoked session retained pointer state: revoked=%t pressed=%v", session.revoked, session.pressed)
	}
}

type blockingPointerReleaseExecutor struct {
	*recordingExecutor
	started chan struct{}
	allow   chan struct{}
}

func (executor *blockingPointerReleaseExecutor) ButtonUp(ctx context.Context, button string) error {
	close(executor.started)
	select {
	case <-executor.allow:
	case <-ctx.Done():
		return ctx.Err()
	}
	return executor.recordingExecutor.ButtonUp(ctx, button)
}
