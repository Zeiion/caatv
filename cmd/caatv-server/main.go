package main

import (
	"context"
	"flag"
	"io"
	"io/fs"
	"log"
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
		addr      = flag.String("addr", ":4545", "listen address")
		dataDir   = flag.String("data-dir", ".caatv", "directory for state")
		name      = flag.String("name", "", "device display name")
		assetsDir = flag.String("assets-dir", "", "optional filesystem asset root containing static/")
		shutdown  = flag.Duration("shutdown-timeout", 5*time.Second, "graceful shutdown timeout")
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
		logger.Fatalf("init store: %v", err)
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
		logger.Fatalf("init app: %v", err)
	}

	server := &http.Server{
		Addr:         *addr,
		Handler:      application.Routes(),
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

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("listen: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), *shutdown)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("shutdown: %v", err)
	}
}

func newLogger(dataDir string) (*log.Logger, func()) {
	writers := []io.Writer{os.Stdout}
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

	logger := log.New(io.MultiWriter(writers...), "[caatv] ", log.LstdFlags|log.Lmsgprefix)
	if logFileErr != nil {
		logger.Printf("log-file unavailable: %v", logFileErr)
	} else {
		logger.Printf("log-file=%s", logPath)
	}
	return logger, cleanup
}

func logUnhandledPanic(logger *log.Logger) {
	if recovered := recover(); recovered != nil {
		logger.Printf("panic: %v\n%s", recovered, debug.Stack())
		panic(recovered)
	}
}
