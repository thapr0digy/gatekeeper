package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

func TestWriteSyncError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "not configured",
			err:         services.ErrWorkspaceNotConfigured,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Google Workspace integration is not configured",
		},
		{
			name:        "wrapped not configured",
			err:         fmt.Errorf("delta sync: %w", services.ErrWorkspaceNotConfigured),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Google Workspace integration is not configured",
		},
		{
			name:        "other error",
			err:         errors.New("google api unavailable"),
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "sync operation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			writeSyncError(rec, tt.err)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var body response.APIResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Error == nil || body.Error.Message != tt.wantMessage {
				t.Fatalf("error = %+v, want message %q", body.Error, tt.wantMessage)
			}
		})
	}
}
