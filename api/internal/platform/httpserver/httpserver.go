// Package httpserver builds the router from the OpenAPI contract.
package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"ultra-learning-app/api/internal/openapi"
)

// NewRouter serves every route of the contract with the given handlers.
func NewRouter(handlers openapi.StrictServerInterface) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.Recoverer)
	router.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "This route does not exist.")
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "This method is not allowed here.")
	})

	strict := openapi.NewStrictHandlerWithOptions(handlers, nil, openapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: badRequest,
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.ErrorContext(r.Context(), "request failed",
				"request_id", middleware.GetReqID(r.Context()), "method", r.Method, "path", r.URL.Path, "error", err)
			writeError(w, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.")
		},
	})
	return openapi.HandlerWithOptions(strict, openapi.ChiServerOptions{
		BaseRouter:       router,
		ErrorHandlerFunc: badRequest,
	})
}

func badRequest(w http.ResponseWriter, _ *http.Request, _ error) {
	writeError(w, http.StatusBadRequest, "invalid_request", "The request does not match the API contract.")
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(openapi.Error{Code: code, Message: message}); err != nil {
		slog.Error("write error response", "error", err)
	}
}
