package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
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

func TestLoggerRotatesExistingLargeFileAndKeepsRecentDiagnostics(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, "logs")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(logDir, "caatv.log")
	if err := os.WriteFile(path, []byte("previous failure\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 9<<20); err != nil {
		t.Fatal(err)
	}
	logger, closeLog := newLogger(dir)
	logger.Print("service recovered")
	closeLog()
	active, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(active, []byte("service recovered")) || len(active) > 1024 {
		t.Fatalf("active log: bytes=%d, err=%v", len(active), err)
	}
	// Compression runs in the background. The original disappears only after the
	// compressed backup is complete.
	deadline := time.Now().Add(10 * time.Second)
	for {
		backups, _ := filepath.Glob(filepath.Join(logDir, "caatv-*.log.gz"))
		if len(backups) == 1 {
			if _, err := os.Stat(strings.TrimSuffix(backups[0], ".gz")); os.IsNotExist(err) {
				file, err := os.Open(backups[0])
				if err != nil {
					t.Fatal(err)
				}
				defer file.Close()
				z, err := gzip.NewReader(file)
				if err != nil {
					t.Fatal(err)
				}
				defer z.Close()
				header := make([]byte, len("previous failure\n"))
				if _, err := io.ReadFull(z, header); err != nil || string(header) != "previous failure\n" {
					t.Fatalf("archived line: %q, %v", header, err)
				}
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for rotated log")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
