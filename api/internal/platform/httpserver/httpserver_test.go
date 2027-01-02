package httpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"ultra-learning-app/api/internal/openapi"
	"ultra-learning-app/api/internal/platform/httpserver"
)

type failingHandlers struct{}

func (failingHandlers) GetHealth(context.Context, openapi.GetHealthRequestObject) (openapi.GetHealthResponseObject, error) {
	return nil, errors.New("secret detail")
}

func TestErrorsFollowTheContract(t *testing.T) {
	tests := map[string]struct {
		path, wantCode string
		wantStatus     int
	}{
		"unknown route":    {"/api/nope", "not_found", http.StatusNotFound},
		"unexpected error": {"/api/health", "internal_error", http.StatusInternalServerError},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			httpserver.NewRouter(failingHandlers{}).ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil))

			var body openapi.Error
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if recorder.Code != tt.wantStatus || body.Code != tt.wantCode {
				t.Errorf("got %d %q, want %d %q", recorder.Code, body.Code, tt.wantStatus, tt.wantCode)
			}
			if body.Message == "secret detail" {
				t.Error("the internal error reached the client")
			}
		})
	}
}
