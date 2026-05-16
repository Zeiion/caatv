package main

import (
	"context"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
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

	logger := log.New(os.Stdout, "[caatv] ", log.LstdFlags|log.Lmsgprefix)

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
