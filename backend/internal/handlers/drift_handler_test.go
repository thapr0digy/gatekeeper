package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/pkg/response"
	"gorm.io/gorm"
)

// compile-time interface checks
var _ repositories.DriftEventRepository = (*stubDriftRepo)(nil)
var _ repositories.AuditLogRepository = (*stubAuditRepo)(nil)

// stubDriftRepo is a test double for DriftEventRepository.
type stubDriftRepo struct {
	events     []*models.DriftEvent
	total      int64
	event      *models.DriftEvent
	counts     map[string]int64
	openEvent  bool
	lastScan   *time.Time
	err        error
	updateErr  error
	lastFilter *models.DriftEventFilter
	lastLimit  int
	lastOffset int
}

func (s *stubDriftRepo) Create(_ context.Context, _ *models.DriftEvent) error { return s.err }

func (s *stubDriftRepo) GetByID(_ context.Context, _ string) (*models.DriftEvent, error) {
	if s.event == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return s.event, s.err
}

func (s *stubDriftRepo) Update(_ context.Context, _ *models.DriftEvent) error {
	return s.updateErr
}

func (s *stubDriftRepo) List(_ context.Context, filter *models.DriftEventFilter, limit, offset int) ([]*models.DriftEvent, int64, error) {
	s.lastFilter = filter
	s.lastLimit = limit
	s.lastOffset = offset
	return s.events, s.total, s.err
}

func (s *stubDriftRepo) CountByStatus(_ context.Context) (map[string]int64, error) {
	return s.counts, s.err
}

func (s *stubDriftRepo) CountWithFilter(_ context.Context, _ *models.DriftEventFilter) (int64, error) {
	return 0, s.err
}

func (s *stubDriftRepo) HasOpenEvent(_ context.Context, _, _ string) (bool, error) {
	return s.openEvent, s.err
}

func (s *stubDriftRepo) GetLastScanTime(_ context.Context) (*time.Time, error) {
	return s.lastScan, s.err
}

// stubAuditRepo is a test double for AuditLogRepository.
type stubAuditRepo struct {
	err error
}

func (s *stubAuditRepo) Create(_ context.Context, _ *models.AuditLog) error { return s.err }

func (s *stubAuditRepo) GetByID(_ context.Context, _ string) (*models.AuditLog, error) {
	return nil, nil
}

func (s *stubAuditRepo) List(_ context.Context, _ *repositories.AuditLogFilter, _, _ int) ([]*models.AuditLog, int64, error) {
	return nil, 0, nil
}

func (s *stubAuditRepo) CountByActions(_ context.Context, _ []models.AuditAction, _ *time.Time) (map[models.AuditAction]int64, error) {
	return nil, nil
}

func (s *stubAuditRepo) GetByUser(_ context.Context, _ string, _ int) ([]*models.AuditLog, error) {
	return nil, nil
}

func (s *stubAuditRepo) GetByResource(_ context.Context, _ models.ResourceType, _ string) ([]*models.AuditLog, error) {
	return nil, nil
}

func newDriftHandler(driftRepo repositories.DriftEventRepository, auditRepo repositories.AuditLogRepository) *DriftHandler {
	return NewDriftHandler(nil, driftRepo, auditRepo, nil, "test-org")
}

// ---------------------------------------------------------------------------
// GetEvents tests
// ---------------------------------------------------------------------------

func TestDriftHandler_GetEvents_Success(t *testing.T) {
	now := time.Now()
	stub := &stubDriftRepo{
		events: []*models.DriftEvent{
			{ID: "evt-1", ExternalUser: "alice", DetectedAt: now, RemediationStatus: models.DriftStatusPending},
			{ID: "evt-2", ExternalUser: "bob", DetectedAt: now, RemediationStatus: models.DriftStatusPending},
		},
		total: 2,
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events?page=1&per_page=10", nil)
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
	if resp.Meta.Total != 2 {
		t.Errorf("expected total=2, got %d", resp.Meta.Total)
	}
	if resp.Meta.TotalPages != 1 {
		t.Errorf("expected total_pages=1, got %d", resp.Meta.TotalPages)
	}
	if stub.lastLimit != 10 {
		t.Errorf("expected limit=10, got %d", stub.lastLimit)
	}
	if stub.lastOffset != 0 {
		t.Errorf("expected offset=0, got %d", stub.lastOffset)
	}
}

func TestDriftHandler_GetEvents_DefaultPagination(t *testing.T) {
	stub := &stubDriftRepo{
		events: []*models.DriftEvent{},
		total:  0,
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events", nil)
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
	if stub.lastLimit != 20 {
		t.Errorf("expected limit=20, got %d", stub.lastLimit)
	}
}

func TestDriftHandler_GetEvents_WithStatusFilter(t *testing.T) {
	stub := &stubDriftRepo{
		events: []*models.DriftEvent{},
		total:  0,
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events?status=pending", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if stub.lastFilter == nil {
		t.Fatal("expected filter to be set")
	}
	if stub.lastFilter.Status != "pending" {
		t.Errorf("expected filter status=pending, got %s", stub.lastFilter.Status)
	}
}

func TestDriftHandler_GetEvents_WithProviderFilter(t *testing.T) {
	stub := &stubDriftRepo{
		events: []*models.DriftEvent{},
		total:  0,
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events?provider=github", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if stub.lastFilter.Provider != "github" {
		t.Errorf("expected filter provider=github, got %s", stub.lastFilter.Provider)
	}
}

func TestDriftHandler_GetEvents_WithDateFilters(t *testing.T) {
	stub := &stubDriftRepo{
		events: []*models.DriftEvent{},
		total:  0,
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events?start_date=2026-01-01&end_date=2026-01-31", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if stub.lastFilter.StartDate == nil {
		t.Fatal("expected start_date filter to be set")
	}
	expectedStart, _ := time.Parse("2006-01-02", "2026-01-01")
	if !stub.lastFilter.StartDate.Equal(expectedStart) {
		t.Errorf("expected start_date=%v, got %v", expectedStart, *stub.lastFilter.StartDate)
	}
	if stub.lastFilter.EndDate == nil {
		t.Fatal("expected end_date filter to be set")
	}
	expectedEnd, _ := time.Parse("2006-01-02", "2026-01-31")
	expectedEnd = expectedEnd.Add(24*time.Hour - time.Second)
	if !stub.lastFilter.EndDate.Equal(expectedEnd) {
		t.Errorf("expected end_date=%v, got %v", expectedEnd, *stub.lastFilter.EndDate)
	}
}

func TestDriftHandler_GetEvents_Empty(t *testing.T) {
	stub := &stubDriftRepo{
		events: []*models.DriftEvent{},
		total:  0,
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Meta.Total != 0 {
		t.Errorf("expected total=0, got %d", resp.Meta.Total)
	}
	if resp.Meta.TotalPages != 0 {
		t.Errorf("expected total_pages=0, got %d", resp.Meta.TotalPages)
	}
}

func TestDriftHandler_GetEvents_Error(t *testing.T) {
	stub := &stubDriftRepo{
		err: errors.New("database connection lost"),
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Success {
		t.Error("expected success=false")
	}
}

func TestDriftHandler_GetEvents_PaginationOffset(t *testing.T) {
	stub := &stubDriftRepo{
		events: []*models.DriftEvent{},
		total:  50,
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events?page=3&per_page=10", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if stub.lastOffset != 20 {
		t.Errorf("expected offset=20 for page 3, got %d", stub.lastOffset)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Meta.TotalPages != 5 {
		t.Errorf("expected total_pages=5, got %d", resp.Meta.TotalPages)
	}
}

func TestDriftHandler_GetEvents_PerPageClamped(t *testing.T) {
	stub := &stubDriftRepo{
		events: []*models.DriftEvent{},
		total:  0,
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/drift/events?per_page=200", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if stub.lastLimit != 20 {
		t.Errorf("expected per_page clamped to 20, got %d", stub.lastLimit)
	}
}

// ---------------------------------------------------------------------------
// Remediate tests
// ---------------------------------------------------------------------------

func TestDriftHandler_Remediate_InvalidBody(t *testing.T) {
	handler := newDriftHandler(&stubDriftRepo{}, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	req := httptest.NewRequest(http.MethodPost, "/drift/evt-1/remediate", bytes.NewBufferString(`{invalid`))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Success {
		t.Error("expected success=false")
	}
}

func TestDriftHandler_Remediate_EventNotFound(t *testing.T) {
	stub := &stubDriftRepo{event: nil}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	body := `{"action":"ignore","notes":"not needed"}`
	req := httptest.NewRequest(http.MethodPost, "/drift/evt-missing/remediate", bytes.NewBufferString(body))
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
	if resp.Error == nil || resp.Error.Message != "Drift event not found" {
		t.Errorf("expected message %q, got %+v", "Drift event not found", resp.Error)
	}
}

func TestDriftHandler_Remediate_LookupFailureIsServerError(t *testing.T) {
	stub := &stubDriftRepo{
		event: &models.DriftEvent{ID: "evt-1"},
		err:   errors.New("database connection lost"),
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	body := `{"action":"ignore","notes":"not needed"}`
	req := httptest.NewRequest(http.MethodPost, "/drift/evt-1/remediate", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500 for a failed lookup, got %d", rr.Code)
	}
}

func TestDriftHandler_Remediate_AlreadyRemediated(t *testing.T) {
	stub := &stubDriftRepo{
		event: &models.DriftEvent{
			ID:                "evt-1",
			RemediationStatus: models.DriftStatusRemoved,
		},
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	body := `{"action":"ignore","notes":"too late"}`
	req := httptest.NewRequest(http.MethodPost, "/drift/evt-1/remediate", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error == nil || resp.Error.Message != "Drift event already remediated" {
		t.Errorf("expected 'Drift event already remediated' error, got %+v", resp.Error)
	}
}

func TestDriftHandler_Remediate_InvalidAction(t *testing.T) {
	stub := &stubDriftRepo{
		event: &models.DriftEvent{
			ID:                "evt-1",
			RemediationStatus: models.DriftStatusPending,
		},
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	body := `{"action":"delete_everything"}`
	req := httptest.NewRequest(http.MethodPost, "/drift/evt-1/remediate", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error == nil || resp.Error.Message != "Invalid action: must be remove_from_github, add_to_google_group, or ignore" {
		t.Errorf("unexpected error message: %+v", resp.Error)
	}
}

func TestDriftHandler_Remediate_IgnoreRequiresNotes(t *testing.T) {
	stub := &stubDriftRepo{
		event: &models.DriftEvent{
			ID:                "evt-1",
			RemediationStatus: models.DriftStatusPending,
		},
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	body := `{"action":"ignore","notes":""}`
	req := httptest.NewRequest(http.MethodPost, "/drift/evt-1/remediate", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}

	var resp response.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error == nil || resp.Error.Message != "Notes required when ignoring drift" {
		t.Errorf("expected 'Notes required when ignoring drift' error, got %+v", resp.Error)
	}
}

func TestDriftHandler_Remediate_IgnoreSuccess(t *testing.T) {
	stub := &stubDriftRepo{
		event: &models.DriftEvent{
			ID:                "evt-1",
			ExternalUser:      "alice",
			ExternalResource:  "team-alpha",
			RemediationStatus: models.DriftStatusPending,
		},
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	body := `{"action":"ignore","notes":"verified with team lead"}`
	req := httptest.NewRequest(http.MethodPost, "/drift/evt-1/remediate", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	// Remediate responds with response.JSON(w, 200, event) — raw DriftEvent, not APIResponse
	var event models.DriftEvent
	if err := json.NewDecoder(rr.Body).Decode(&event); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if event.RemediationStatus != models.DriftStatusIgnored {
		t.Errorf("expected status=ignored, got %s", event.RemediationStatus)
	}
	if event.Notes != "verified with team lead" {
		t.Errorf("expected notes='verified with team lead', got %s", event.Notes)
	}
}

func TestDriftHandler_Remediate_AddToGoogleGroupSuccess(t *testing.T) {
	stub := &stubDriftRepo{
		event: &models.DriftEvent{
			ID:                "evt-2",
			ExternalUser:      "bob",
			ExternalResource:  "team-beta",
			RemediationStatus: models.DriftStatusPending,
		},
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	body := `{"action":"add_to_google_group","notes":"approved by manager"}`
	req := httptest.NewRequest(http.MethodPost, "/drift/evt-2/remediate", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	if stub.event.RemediationStatus != models.DriftStatusApproved {
		t.Errorf("expected status=approved, got %s", stub.event.RemediationStatus)
	}
}

func TestDriftHandler_Remediate_UpdateError(t *testing.T) {
	stub := &stubDriftRepo{
		event: &models.DriftEvent{
			ID:                "evt-1",
			RemediationStatus: models.DriftStatusPending,
		},
		updateErr: errors.New("db write failed"),
	}
	handler := newDriftHandler(stub, &stubAuditRepo{})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /drift/{id}/remediate", handler.Remediate)

	body := `{"action":"ignore","notes":"test"}`
	req := httptest.NewRequest(http.MethodPost, "/drift/evt-1/remediate", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rr.Code)
	}
}
