package handlers

import (
	"net/http"

	"github.com/yourorg/gatekeeper/pkg/response"
)

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// Health handles the health check endpoint.
func Health(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, HealthResponse{
			Status:  "ok",
			Version: version,
		})
	}
}
