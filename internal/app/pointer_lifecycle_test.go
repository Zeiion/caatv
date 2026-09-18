package app

import (
	"caatv/internal/control"
	"context"
	"github.com/gorilla/websocket"
	"io"
	"log"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type pointerLifecycleExecutor struct {
	control.Executor
	events chan string
}

func (e *pointerLifecycleExecutor) ButtonDown(_ context.Context, button string) error {
	e.events <- "down:" + button
	return nil
}
func (e *pointerLifecycleExecutor) ButtonUp(_ context.Context, button string) error {
	e.events <- "up:" + button
	return nil
}
func (e *pointerLifecycleExecutor) MovePointer(_ context.Context, dx, dy float64) error {
	e.events <- "move"
	return nil
}

func TestCastStopKeepsPointerConnectionAndDisconnectReleasesDrag(t *testing.T) {
	exec := &pointerLifecycleExecutor{Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)), events: make(chan string, 8)}
	app := newCastTestAppWithExecutor(t, exec)
	server := httptest.NewServer(app.Routes())
	defer server.Close()
	device, err := app.store.PairDevice("Mouse test")
	if err != nil {
		t.Fatal(err)
	}
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws?token="+device.Token, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var ready map[string]string
	if err := conn.ReadJSON(&ready); err != nil {
		t.Fatal(err)
	}
	expect := func(want string) {
		t.Helper()
		select {
		case got := <-exec.events:
			if got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timeout waiting for %s", want)
		}
	}
	send := func(kind string) {
		t.Helper()
		if err := conn.WriteJSON(wsMessage{Type: kind, Button: "left", DX: 2, DY: 1}); err != nil {
			t.Fatal(err)
		}
	}
	app.castMu.Lock()
	app.castSession = CastStatus{ID: "test-cast", Active: true, Status: "playing"}
	app.castMu.Unlock()
	send("pointer.move")
	expect("move")
	app.stopCast("test")
	send("pointer.move")
	expect("move")
	send("pointer.down")
	expect("down:left")
	conn.Close()
	expect("up:left")
}
