// Package config reads the configuration from environment variables. It is the
// only package that reads them.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
)

type Config struct {
	Port              string
	DatabaseURL       string
	DatabaseAuthToken string
	LogLevel          slog.Level
	ShutdownTimeout   time.Duration
	Version           string
}

// Load returns every configuration error at once.
func Load() (Config, error) {
	cfg := Config{
		Port:              getenv("PORT", "4000"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		DatabaseAuthToken: os.Getenv("DATABASE_AUTH_TOKEN"),
		Version:           getenv("APP_VERSION", "dev"),
	}
	var errs []error
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(getenv("LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	timeout, err := time.ParseDuration(getenv("SHUTDOWN_TIMEOUT", "10s"))
	if err != nil {
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err))
	}
	cfg.ShutdownTimeout = timeout
	return cfg, errors.Join(errs...)
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
