// Command api serves the HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ultra-learning-app/api/internal/features/health"
	"ultra-learning-app/api/internal/platform/config"
	"ultra-learning-app/api/internal/platform/database"
	"ultra-learning-app/api/internal/platform/httpserver"
)

// handlers gathers one handler per feature. The compiler refuses a route of
// the contract that no feature implements.
type handlers struct {
	*health.Handler
}

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("configuration: %w", err)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))

	db, err := database.Open(cfg.DatabaseURL, cfg.DatabaseAuthToken)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	server := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: httpserver.NewRouter(handlers{
			Handler: health.NewHandler(health.NewService(health.NewSQLRepository(db), cfg.Version)),
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("api started", "port", cfg.Port, "version", cfg.Version)

	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
