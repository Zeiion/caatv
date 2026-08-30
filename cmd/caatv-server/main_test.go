package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestFatalfWritesSynchronousStderr(t *testing.T) {
	if os.Getenv("CAATV_TEST_FATALF") == "1" {
		fatalf(log.New(io.Discard, "", 0), "listen: %s", "address in use")
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestFatalfWritesSynchronousStderr")
	cmd.Env = append(os.Environ(), "CAATV_TEST_FATALF=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got err=%v stderr=%q", err, stderr.String())
	}
	if !strings.Contains(stderr.String(), "[caatv] listen: address in use") {
		t.Fatalf("fatal stderr missing startup error: %q", stderr.String())
	}
}

func TestNonBlockingWriterDoesNotWaitForSlowTarget(t *testing.T) {
	target := &blockingWriter{release: make(chan struct{})}
	writer := newNonBlockingWriter(target, 1)
	done := make(chan struct{})
	go func() {
		for i := 0; i < 1024; i++ {
			_, _ = writer.Write([]byte("line\n"))
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		close(target.release)
		t.Fatal("non-blocking writer waited for slow target")
	}
	close(target.release)
}

func TestLocalShutdownHandlerAcceptsLoopbackToken(t *testing.T) {
	requested := make(chan struct{}, 1)
	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/shutdown", nil)
	request.RemoteAddr = "127.0.0.1:54321"
	request.Header.Set("X-CAATV-Shutdown", "secret-token")
	response := httptest.NewRecorder()

	localShutdownHandler("secret-token", requested).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	select {
	case <-requested:
	default:
		t.Fatal("expected shutdown signal")
	}
}

func TestLocalShutdownHandlerRejectsUntrustedRequests(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		remoteAddr string
		token      string
		wantStatus int
	}{
		{name: "wrong method", method: http.MethodGet, remoteAddr: "127.0.0.1:54321", token: "secret-token", wantStatus: http.StatusMethodNotAllowed},
		{name: "remote client", method: http.MethodPost, remoteAddr: "192.0.2.10:54321", token: "secret-token", wantStatus: http.StatusForbidden},
		{name: "wrong token", method: http.MethodPost, remoteAddr: "127.0.0.1:54321", token: "wrong-token!", wantStatus: http.StatusForbidden},
		{name: "empty configured token", method: http.MethodPost, remoteAddr: "[::1]:54321", token: "secret-token", wantStatus: http.StatusForbidden},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			configuredToken := "secret-token"
			if test.name == "empty configured token" {
				configuredToken = ""
			}
			requested := make(chan struct{}, 1)
			request := httptest.NewRequest(test.method, "http://127.0.0.1/api/shutdown", nil)
			request.RemoteAddr = test.remoteAddr
			request.Header.Set("X-CAATV-Shutdown", test.token)
			response := httptest.NewRecorder()

			localShutdownHandler(configuredToken, requested).ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", test.wantStatus, response.Code, response.Body.String())
			}
			select {
			case <-requested:
				t.Fatal("unexpected shutdown signal")
			default:
			}
		})
	}
}

type blockingWriter struct {
	release chan struct{}
}

func (w *blockingWriter) Write(p []byte) (int, error) {
	<-w.release
	return len(p), nil
}
