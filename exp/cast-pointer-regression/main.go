// Run as a .test.exe so the existing backend disables native mpv.
// Uses the real App/router/WebSocket lifecycle with a recording input executor.
package main

import (
	"bytes"
	"caatv/internal/app"
	"caatv/internal/control"
	"caatv/internal/store"
	"caatv/ui"
	"context"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type recorder struct {
	control.Executor
	events chan string
}

func (e *recorder) MovePointer(context.Context, float64, float64) error {
	e.events <- "move"
	return nil
}
func (e *recorder) ButtonDown(_ context.Context, b string) error { e.events <- "down:" + b; return nil }
func (e *recorder) ButtonUp(_ context.Context, b string) error   { e.events <- "up:" + b; return nil }
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	start := time.Now()
	dir, err := os.MkdirTemp("", "caatv-pointer-regression-")
	must(err)
	db, err := store.New(filepath.Join(dir, "state.json"))
	must(err)
	logger := log.New(io.Discard, "", 0)
	input := &recorder{control.NewNoopExecutor(logger), make(chan string, 16)}
	a, err := app.New(app.Options{Addr: "127.0.0.1:0", DeviceName: "Regression", Store: db, Executor: input, Logger: logger, Assets: ui.Files})
	must(err)
	defer a.Close()
	server := httptest.NewServer(a.Routes())
	defer server.Close()
	device, err := db.PairDevice("Test")
	must(err)
	// Cookie-only authentication reproduces WebView sessions without localStorage tokens.
	headers := http.Header{"Cookie": []string{"caatv_token=" + device.Token}}
	ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws", headers)
	must(err)
	defer ws.Close()
	var ready map[string]any
	must(ws.ReadJSON(&ready))
	post := func(path string, payload any) map[string]any {
		b, _ := json.Marshal(payload)
		resp, err := http.Post(server.URL+path, "application/json", bytes.NewReader(b))
		must(err)
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		must(err)
		if resp.StatusCode != 200 {
			panic(string(body))
		}
		var result map[string]any
		must(json.Unmarshal(body, &result))
		return result
	}
	expect := func(want string) {
		select {
		case got := <-input.events:
			if got != want {
				panic(fmt.Sprintf("got %s want %s", got, want))
			}
		case <-time.After(3 * time.Second):
			panic("timeout: " + want)
		}
	}
	send := func(kind string) {
		must(ws.WriteJSON(map[string]any{"type": kind, "button": "left", "dx": 2, "dy": 1}))
	}
	// Local static web content avoids external network dependencies and real windows.
	cast := post("/api/cast/start", map[string]any{"url": server.URL + "/remote", "title": "Regression cast", "mode": "web"})
	if cast["active"] != true {
		panic("cast did not activate")
	}
	send("pointer.move")
	expect("move")
	stopped := post("/api/cast/stop", map[string]any{})
	if stopped["active"] != false {
		panic("cast did not stop")
	}
	send("pointer.move")
	expect("move")
	send("ping")
	var pong map[string]any
	must(ws.ReadJSON(&pong))
	if pong["type"] != "pong" {
		panic("socket lost after stop")
	}
	send("pointer.down")
	expect("down:left")
	ws.Close()
	expect("up:left")
	fmt.Printf("PASS active Cast stop preserves mouse movement and WebSocket heartbeat; cookie authentication works; disconnect releases held drag (%s)\n", time.Since(start).Round(time.Millisecond))
}
