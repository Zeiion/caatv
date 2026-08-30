package main

import (
	"bytes"
	"io"
	"log"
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

type blockingWriter struct {
	release chan struct{}
}

func (w *blockingWriter) Write(p []byte) (int, error) {
	<-w.release
	return len(p), nil
}
