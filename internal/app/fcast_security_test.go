package app

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestFCastRejectsActiveInlineContent(t *testing.T) {
	application := newCastTestApp(t)
	for _, container := range []string{"text/html", "text/html; charset=utf-8", "image/svg+xml", "application/xhtml+xml", "application/xml", "text/html\r\nX-Test: unsafe"} {
		t.Run(container, func(t *testing.T) {
			err := application.playFCast(fcastPlayMessage{Container: container, Content: "<script>unsafe()</script>"})
			if err == nil {
				t.Fatal("active inline content was accepted")
			}
			if application.fcastContent.Token != "" || application.currentCastStatus().Active {
				t.Fatal("rejected content changed playback or was published")
			}
		})
	}
}

func TestFCastInlineContentRetainsManifestTypesAndIsSandboxed(t *testing.T) {
	application := newCastTestApp(t)
	for _, container := range []string{"application/vnd.apple.mpegurl", "application/dash+xml", "audio/mpeg", "video/mp4", "application/octet-stream"} {
		t.Run(container, func(t *testing.T) {
			application.fcastContent = fcastContent{Token: "test-manifest", Body: []byte("manifest bytes"), ContentType: container}
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				response := httptest.NewRecorder()
				application.Routes().ServeHTTP(response, httptest.NewRequest(method, "/api/fcast/content/test-manifest", nil))
				if response.Code != http.StatusOK || response.Header().Get("Content-Type") != container {
					t.Fatalf("status=%d headers=%v", response.Code, response.Header())
				}
				if !strings.Contains(response.Header().Get("Content-Security-Policy"), "sandbox") || response.Header().Get("X-Content-Type-Options") != "nosniff" {
					t.Fatalf("inline response lacks document isolation: %v", response.Header())
				}
				if method == http.MethodGet && response.Body.String() != "manifest bytes" {
					t.Fatal("manifest body changed")
				}
				if method == http.MethodHead && response.Body.Len() != 0 {
					t.Fatal("HEAD returned a response body")
				}
			}
		})
	}
}

func TestFCastContentDefensivelyDownloadsUnknownTypes(t *testing.T) {
	application := newCastTestApp(t)
	application.fcastContent = fcastContent{Token: "legacy", Body: []byte("<svg></svg>"), ContentType: "image/svg+xml"}
	response := httptest.NewRecorder()
	application.handleFCastContent(response, httptest.NewRequest(http.MethodGet, "/api/fcast/content/legacy", nil))
	if response.Header().Get("Content-Type") != "application/octet-stream" || response.Header().Get("Content-Disposition") != "attachment" {
		t.Fatalf("untrusted content could render as a document: %v", response.Header())
	}
}

// Run with -race: negotiation is read by broadcasts outside the session's
// packet-reading goroutine, so sequential protocol tests cannot detect this bug.
func TestFCastConcurrentVersionNegotiationAndBroadcast(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	session := &fcastSession{conn: server, version: 2}
	drained := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, client)
		close(drained)
	}()
	var workers sync.WaitGroup
	errors := make(chan error, 2)
	workers.Add(2)
	go func() {
		defer workers.Done()
		for i := 0; i < 200; i++ {
			body, _ := json.Marshal(map[string]int{"version": 1 + i%2})
			if err := session.handle(fcastOpcodeVersion, body); err != nil {
				errors <- err
				return
			}
		}
	}()
	go func() {
		defer workers.Done()
		for i := 0; i < 200; i++ {
			if err := session.send(fcastOpcodePlaybackUpdate, map[string]any{"time": i, "generationTime": i}); err != nil {
				errors <- err
				return
			}
		}
	}()
	workers.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
	_ = server.Close()
	<-drained
}
