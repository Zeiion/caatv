package main

import (
	"context"
	"crypto/subtle"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"caatv/internal/app"
	"caatv/internal/control"
	"caatv/internal/store"
	"caatv/ui"
)

func main() {
	var (
		addr          = flag.String("addr", ":4545", "listen address")
		dataDir       = flag.String("data-dir", ".caatv", "directory for state")
		name          = flag.String("name", "", "device display name")
		assetsDir     = flag.String("assets-dir", "", "optional filesystem asset root containing static/")
		parentPID     = flag.Int("parent-pid", 0, "optional parent process id; exit when it exits")
		shutdownToken = flag.String("shutdown-token", "", "optional loopback shutdown token used by the desktop shell")
		shutdown      = flag.Duration("shutdown-timeout", 5*time.Second, "graceful shutdown timeout")
	)
	flag.Parse()

	logger, closeLog := newLogger(*dataDir)
	defer closeLog()
	defer logUnhandledPanic(logger)

	deviceName := *name
	if deviceName == "" {
		host, err := os.Hostname()
		if err != nil {
			host = "CAATV Host"
		}
		deviceName = host
	}

	stateStore, err := store.New(filepath.Join(*dataDir, "state.json"))
	if err != nil {
		fatalf(logger, "init store: %v", err)
	}

	var assets fs.FS = ui.Files
	if *assetsDir != "" {
		assets = os.DirFS(*assetsDir)
		logger.Printf("assets-dir=%s", *assetsDir)
	}

	application, err := app.New(app.Options{
		Addr:       *addr,
		DeviceName: deviceName,
		Store:      stateStore,
		Executor:   control.NewDefaultExecutor(logger),
		Logger:     logger,
		Assets:     assets,
	})
	if err != nil {
		fatalf(logger, "init app: %v", err)
	}
	defer application.Close()

	shutdownRequested := make(chan struct{}, 1)
	routes := http.NewServeMux()
	routes.HandleFunc("/api/shutdown", localShutdownHandler(*shutdownToken, shutdownRequested))
	routes.Handle("/", application.Routes())

	server := &http.Server{
		Addr:         *addr,
		Handler:      routes,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorLog:     logger,
	}

	logger.Printf("device=%s executor=%s", deviceName, application.ExecutorName())
	for _, url := range application.ListenURLs() {
		logger.Printf("url=%s", url)
	}
	logger.Printf("remote=%s", application.PrimaryRemoteURL())
	logger.Printf("host-console=%s/host", application.PrimaryRemoteURL())

	serveErr := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serveErr <- err
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if *parentPID > 0 {
		var cancelParentWatch context.CancelFunc
		ctx, cancelParentWatch = context.WithCancel(ctx)
		defer cancelParentWatch()
		go watchParentProcess(ctx, *parentPID, logger, cancelParentWatch)
	}

	select {
	case err := <-serveErr:
		application.Close()
		fatalf(logger, "listen: %v", err)
	case <-shutdownRequested:
		logger.Printf("local shutdown requested")
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), *shutdown)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("shutdown: %v", err)
	}
}

func localShutdownHandler(shutdownToken string, shutdownRequested chan<- struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		providedToken := r.Header.Get("X-CAATV-Shutdown")
		if shutdownToken == "" || len(providedToken) != len(shutdownToken) || subtle.ConstantTimeCompare([]byte(providedToken), []byte(shutdownToken)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
		select {
		case shutdownRequested <- struct{}{}:
		default:
		}
	}
}

// watchParentProcess shuts the server down when the launcher that started it
// (passed via --parent-pid) goes away, so a sidecar/server never outlives its
// owner. It polls liveness and cancels the run context once the parent is gone.
func watchParentProcess(ctx context.Context, pid int, logger *log.Logger, onExit context.CancelFunc) {
	if pid <= 0 {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !parentProcessAlive(pid) {
				logger.Printf("parent process %d exited; shutting down", pid)
				onExit()
				return
			}
		}
	}
}

func fatalf(logger *log.Logger, format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	logger.Print(message)
	_, _ = fmt.Fprintf(os.Stderr, "[caatv] %s\n", message)
	os.Exit(1)
}

func newLogger(dataDir string) (*log.Logger, func()) {
	writers := []io.Writer{}
	cleanup := func() {}
	logPath := filepath.Join(dataDir, "logs", "caatv.log")
	var logFileErr error

	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		logFileErr = err
	} else {
		file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			logFileErr = err
		} else {
			writers = append(writers, file)
			cleanup = func() {
				_ = file.Close()
			}
		}
	}

	writers = append(writers, newNonBlockingWriter(os.Stdout, 256))
	logger := log.New(io.MultiWriter(writers...), "[caatv] ", log.LstdFlags|log.Lmsgprefix)
	if logFileErr != nil {
		logger.Printf("log-file unavailable: %v", logFileErr)
	} else {
		logger.Printf("log-file=%s", logPath)
	}
	return logger, cleanup
}

type nonBlockingWriter struct {
	target io.Writer
	ch     chan []byte
}

func newNonBlockingWriter(target io.Writer, capacity int) io.Writer {
	writer := &nonBlockingWriter{
		target: target,
		ch:     make(chan []byte, capacity),
	}
	go writer.run()
	return writer
}

func (w *nonBlockingWriter) Write(p []byte) (int, error) {
	line := append([]byte(nil), p...)
	select {
	case w.ch <- line:
	default:
	}
	return len(p), nil
}

func (w *nonBlockingWriter) run() {
	for line := range w.ch {
		_, _ = w.target.Write(line)
	}
}

func logUnhandledPanic(logger *log.Logger) {
	if recovered := recover(); recovered != nil {
		logger.Printf("panic: %v\n%s", recovered, debug.Stack())
		panic(recovered)
	}
}
