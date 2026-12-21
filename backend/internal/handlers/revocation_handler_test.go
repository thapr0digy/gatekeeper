package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// ensure stubRevocationMonitor implements RevocationMonitor at compile time
var _ RevocationMonitor = (*stubRevocationMonitor)(nil)

// stubRevocationMonitor is a test double that returns canned responses.
type stubRevocationMonitor struct {
	summary    *services.RevocationSummary
	result     *services.RevocationEventResult
	entry      *services.RevocationEventEntry
	err        error
	retryErr   error
	resolveErr error
	lastID     string
	lastFilt   services.RevocationEventFilter
}

func (s *stubRevocationMonitor) GetSummary(_ context.Context) (*services.RevocationSummary, error) {
	return s.summary, s.err
}

func (s *stubRevocationMonitor) GetEvents(_ context.Context, filter services.RevocationEventFilter, _, _ int) (*services.RevocationEventResult, error) {
	s.lastFilt = filter
	return s.result, s.err
}

func (s *stubRevocationMonitor) GetEventByID(_ context.Context, id string) (*services.RevocationEventEntry, error) {
	s.lastID = id
	return s.entry, s.err
}

func (s *stubRevocationMonitor) RetryEvent(_ context.Context, id string) error {
	s.lastID = id
	return s.retryErr
}

func (s *stubRevocationMonitor) ResolveEvent(_ context.Context, id string) error {
	s.lastID = id
	return s.resolveErr
}

func TestRevocationHandler_GetSummary(t *testing.T) {
	stub := &stubRevocationMonitor{
		summary: &services.RevocationSummary{
			TotalQueued:      5,
			TotalCompleted:   30,
			TotalFailed:      4,
			TotalSkipped:     3,
			FailedLast24h:    1,
			CompletedLast24h: 10,
			NatsConnected:    true,
		},
	}
	handler := NewRevocationHandler(stub)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/revocations/summary", nil)
	rr := httptest.NewRecorder()

	handler.GetSummary(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.Data == nil {
		t.Fatal("expected data in response")
	}
}

func TestRevocationHandler_GetEvents(t *testing.T) {
	now := time.Now()
	stub := &stubRevocationMonitor{
		result: &services.RevocationEventResult{
			Events: []services.RevocationEventEntry{
				{
					ID:              "evt-1",
					Action:          "revocation.completed",
					UserEmail:       "alice@example.com",
					ApplicationName: "Slack",
					CreatedAt:       now,
				},
			},
			Total: 1,
		},
	}
	handler := NewRevocationHandler(stub)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/revocations/events?status=completed&page=1&per_page=10", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.Meta == nil {
		t.Fatal("expected meta in response")
	}
	if resp.Meta.Page != 1 {
		t.Errorf("expected page=1, got %d", resp.Meta.Page)
	}
	if resp.Meta.PerPage != 10 {
		t.Errorf("expected per_page=10, got %d", resp.Meta.PerPage)
	}
	if resp.Meta.Total != 1 {
		t.Errorf("expected total=1, got %d", resp.Meta.Total)
	}
	if resp.Meta.TotalPages != 1 {
		t.Errorf("expected total_pages=1, got %d", resp.Meta.TotalPages)
	}
	if stub.lastFilt.Status != "completed" {
		t.Errorf("expected filter status=completed, got %s", stub.lastFilt.Status)
	}
}

func TestRevocationHandler_GetEvents_DefaultPagination(t *testing.T) {
	stub := &stubRevocationMonitor{
		result: &services.RevocationEventResult{
			Events: []services.RevocationEventEntry{},
			Total:  0,
		},
	}
	handler := NewRevocationHandler(stub)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/revocations/events", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Meta.PerPage != 20 {
		t.Errorf("expected default per_page=20, got %d", resp.Meta.PerPage)
	}
}

func TestRevocationHandler_GetEvents_PageBeyondIntRange(t *testing.T) {
	stub := &stubRevocationMonitor{
		result: &services.RevocationEventResult{
			Events: []services.RevocationEventEntry{},
			Total:  0,
		},
	}
	handler := NewRevocationHandler(stub)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/revocations/events?page=99999999999999999999", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Meta.Page != 1 {
		t.Errorf("expected out-of-range page to fall back to 1, got %d", resp.Meta.Page)
	}
}

func TestRevocationHandler_GetEvent_Found(t *testing.T) {
	now := time.Now()
	stub := &stubRevocationMonitor{
		entry: &services.RevocationEventEntry{
			ID:              "evt-42",
			Action:          "revocation.failed",
			UserEmail:       "bob@example.com",
			ApplicationName: "GitHub",
			Error:           "timeout contacting Google API",
			CreatedAt:       now,
		},
	}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /events/{id}", handler.GetEvent)

	req := httptest.NewRequest(http.MethodGet, "/events/evt-42", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
	if stub.lastID != "evt-42" {
		t.Errorf("expected id=evt-42, got %s", stub.lastID)
	}
}

func TestRevocationHandler_GetEvent_NotFound(t *testing.T) {
	stub := &stubRevocationMonitor{
		entry: nil,
	}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /events/{id}", handler.GetEvent)

	req := httptest.NewRequest(http.MethodGet, "/events/nonexistent", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Success {
		t.Error("expected success=false for not found")
	}
}

func TestRevocationHandler_RetryEvent_Success(t *testing.T) {
	stub := &stubRevocationMonitor{retryErr: nil}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events/{id}/retry", handler.RetryEvent)

	req := httptest.NewRequest(http.MethodPost, "/events/evt-1/retry", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if stub.lastID != "evt-1" {
		t.Errorf("expected id=evt-1, got %s", stub.lastID)
	}
}

func TestRevocationHandler_RetryEvent_NotFound(t *testing.T) {
	stub := &stubRevocationMonitor{retryErr: services.ErrEventNotFound}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events/{id}/retry", handler.RetryEvent)

	req := httptest.NewRequest(http.MethodPost, "/events/evt-x/retry", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}
}

func TestRevocationHandler_RetryEvent_Conflict(t *testing.T) {
	stub := &stubRevocationMonitor{retryErr: services.ErrEventNotFailed}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events/{id}/retry", handler.RetryEvent)

	req := httptest.NewRequest(http.MethodPost, "/events/evt-ok/retry", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", rr.Code)
	}
}

func TestRevocationHandler_RetryEvent_ServiceUnavailable(t *testing.T) {
	stub := &stubRevocationMonitor{retryErr: services.ErrPublisherNotAvailable}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events/{id}/retry", handler.RetryEvent)

	req := httptest.NewRequest(http.MethodPost, "/events/evt-1/retry", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status 503, got %d", rr.Code)
	}
}

func TestRevocationHandler_ResolveEvent_Success(t *testing.T) {
	stub := &stubRevocationMonitor{resolveErr: nil}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events/{id}/resolve", handler.ResolveEvent)

	req := httptest.NewRequest(http.MethodPost, "/events/evt-1/resolve", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if stub.lastID != "evt-1" {
		t.Errorf("expected id=evt-1, got %s", stub.lastID)
	}
}

func TestRevocationHandler_ResolveEvent_NotFound(t *testing.T) {
	stub := &stubRevocationMonitor{resolveErr: services.ErrEventNotFound}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events/{id}/resolve", handler.ResolveEvent)

	req := httptest.NewRequest(http.MethodPost, "/events/evt-x/resolve", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}
}

func TestRevocationHandler_ResolveEvent_Conflict(t *testing.T) {
	stub := &stubRevocationMonitor{resolveErr: services.ErrEventNotFailed}
	handler := NewRevocationHandler(stub)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events/{id}/resolve", handler.ResolveEvent)

	req := httptest.NewRequest(http.MethodPost, "/events/evt-ok/resolve", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", rr.Code)
	}
}
