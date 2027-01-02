package health_test

import (
	"context"
	"errors"
	"testing"

	"ultra-learning-app/api/internal/features/health"
)

type stubRepository struct{ err error }

func (s stubRepository) Ping(context.Context) error { return s.err }

func TestCheckReturnsVersionWhenDatabaseAnswers(t *testing.T) {
	status, err := health.NewService(stubRepository{}, "abc123").Check(t.Context())
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if status.Version != "abc123" {
		t.Errorf("Version = %q, want abc123", status.Version)
	}
}

func TestCheckIsUnavailableWhenDatabaseFails(t *testing.T) {
	_, err := health.NewService(stubRepository{err: errors.New("down")}, "abc123").Check(t.Context())
	if !errors.Is(err, health.ErrUnavailable) {
		t.Errorf("Check() error = %v, want ErrUnavailable", err)
	}
}
