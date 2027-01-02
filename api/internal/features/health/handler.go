package health

import (
	"context"
	"errors"
	"log/slog"

	"ultra-learning-app/api/internal/openapi"
)

// Handler translates between the HTTP contract and the service.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetHealth(ctx context.Context, _ openapi.GetHealthRequestObject) (openapi.GetHealthResponseObject, error) {
	status, err := h.service.Check(ctx)
	if errors.Is(err, ErrUnavailable) {
		slog.ErrorContext(ctx, "health check failed", "error", err)
		return openapi.GetHealth503JSONResponse{
			Code:    "service_unavailable",
			Message: "The database does not answer.",
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return openapi.GetHealth200JSONResponse{Status: openapi.Ok, Version: status.Version}, nil
}
