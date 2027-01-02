// Package health tells whether the API and its database answer.
package health

import (
	"context"
	"errors"
	"fmt"
)

// ErrUnavailable means a dependency of the API does not answer.
var ErrUnavailable = errors.New("service unavailable")

// Repository is what the service needs from the database.
type Repository interface {
	Ping(ctx context.Context) error
}

// Status is the state of a healthy API.
type Status struct {
	Version string
}

type Service struct {
	repository Repository
	version    string
}

func NewService(repository Repository, version string) *Service {
	return &Service{repository: repository, version: version}
}

// Check returns ErrUnavailable when the database does not answer.
func (s *Service) Check(ctx context.Context) (Status, error) {
	if err := s.repository.Ping(ctx); err != nil {
		return Status{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return Status{Version: s.version}, nil
}
