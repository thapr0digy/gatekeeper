package services

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"gorm.io/gorm"
)

var (
	ErrEventNotFound         = errors.New("revocation event not found")
	ErrEventNotFailed        = errors.New("event is not in failed state")
	ErrPublisherNotAvailable = errors.New("NATS publisher not available")
)

// RevocationMonitorService queries audit logs to provide revocation monitoring data.
type RevocationMonitorService struct {
	auditLogRepo repositories.AuditLogRepository
	js           jetstream.JetStream
	publisher    RevocationPublisher
}

// NewRevocationMonitorService creates a RevocationMonitorService with the given dependencies.
func NewRevocationMonitorService(auditLogRepo repositories.AuditLogRepository, js jetstream.JetStream, publisher RevocationPublisher) *RevocationMonitorService {
	return &RevocationMonitorService{
		auditLogRepo: auditLogRepo,
		js:           js,
		publisher:    publisher,
	}
}

// revocationActions returns all revocation audit action types.
func revocationActions() []models.AuditAction {
	return []models.AuditAction{
		models.AuditActionRevocationQueued,
		models.AuditActionRevocationCompleted,
		models.AuditActionRevocationFailed,
		models.AuditActionRevocationSkipped,
		models.AuditActionRevocationResolved,
	}
}

// statusToAction maps a short status name to its corresponding audit action.
func statusToAction(status string) models.AuditAction {
	switch strings.ToLower(status) {
	case "queued":
		return models.AuditActionRevocationQueued
	case "completed":
		return models.AuditActionRevocationCompleted
	case "failed":
		return models.AuditActionRevocationFailed
	case "skipped":
		return models.AuditActionRevocationSkipped
	case "resolved":
		return models.AuditActionRevocationResolved
	default:
		return ""
	}
}

// GetSummary returns aggregate revocation counts and NATS health status.
func (s *RevocationMonitorService) GetSummary(ctx context.Context) (*RevocationSummary, error) {
	actions := revocationActions()
	last24h := time.Now().Add(-24 * time.Hour)

	allCounts, err := s.auditLogRepo.CountByActions(ctx, actions, nil)
	if err != nil {
		return nil, err
	}

	last24hActions := []models.AuditAction{
		models.AuditActionRevocationCompleted,
		models.AuditActionRevocationFailed,
	}
	recentCounts, err := s.auditLogRepo.CountByActions(ctx, last24hActions, &last24h)
	if err != nil {
		return nil, err
	}

	summary := &RevocationSummary{
		TotalQueued:      int(allCounts[models.AuditActionRevocationQueued]),
		TotalCompleted:   int(allCounts[models.AuditActionRevocationCompleted]),
		TotalFailed:      int(allCounts[models.AuditActionRevocationFailed]),
		TotalSkipped:     int(allCounts[models.AuditActionRevocationSkipped]),
		TotalResolved:    int(allCounts[models.AuditActionRevocationResolved]),
		CompletedLast24h: int(recentCounts[models.AuditActionRevocationCompleted]),
		FailedLast24h:    int(recentCounts[models.AuditActionRevocationFailed]),
		NatsConnected:    s.checkNatsHealth(ctx),
	}

	return summary, nil
}

// GetEvents returns a paginated, filtered list of revocation events.
// When filter.Status is empty, all revocation actions are returned.
// filter.UserEmail is applied in-memory after fetching from the database.
func (s *RevocationMonitorService) GetEvents(ctx context.Context, filter RevocationEventFilter, limit, offset int) (*RevocationEventResult, error) {
	if filter.Status != "" {
		return s.getEventsForAction(ctx, statusToAction(filter.Status), filter, limit, offset)
	}

	return s.getEventsAllActions(ctx, filter, limit, offset)
}

// getEventsForAction queries a single revocation action type.
func (s *RevocationMonitorService) getEventsForAction(ctx context.Context, action models.AuditAction, filter RevocationEventFilter, limit, offset int) (*RevocationEventResult, error) {
	dbFilter := &repositories.AuditLogFilter{
		Action:    action,
		StartDate: filter.StartDate,
		EndDate:   filter.EndDate,
	}

	if filter.UserEmail != "" {
		return s.getEventsWithEmailFilter(ctx, dbFilter, filter.UserEmail, limit, offset)
	}

	logs, total, err := s.auditLogRepo.List(ctx, dbFilter, limit, offset)
	if err != nil {
		return nil, err
	}

	return &RevocationEventResult{
		Events: toEventEntries(logs),
		Total:  int(total),
	}, nil
}

// maxUnfilteredResults caps the number of records loaded when querying all action types
// to prevent unbounded memory usage on large audit_logs tables.
const maxUnfilteredResults = 1000

// getEventsAllActions queries all revocation action types and merges results.
func (s *RevocationMonitorService) getEventsAllActions(ctx context.Context, filter RevocationEventFilter, limit, offset int) (*RevocationEventResult, error) {
	var allEntries []RevocationEventEntry
	totalCount := 0

	perActionLimit := maxUnfilteredResults / len(revocationActions())

	for _, action := range revocationActions() {
		dbFilter := &repositories.AuditLogFilter{
			Action:    action,
			StartDate: filter.StartDate,
			EndDate:   filter.EndDate,
		}

		logs, total, err := s.auditLogRepo.List(ctx, dbFilter, perActionLimit, 0)
		if err != nil {
			return nil, err
		}

		entries := toEventEntries(logs)

		if filter.UserEmail != "" {
			entries = filterByEmail(entries, filter.UserEmail)
			totalCount += len(entries)
		} else {
			totalCount += int(total)
		}

		allEntries = append(allEntries, entries...)
	}

	// Sort merged results chronologically (newest first)
	sort.Slice(allEntries, func(i, j int) bool {
		return allEntries[i].CreatedAt.After(allEntries[j].CreatedAt)
	})

	// Apply pagination in-memory across merged results
	if offset >= len(allEntries) {
		return &RevocationEventResult{Events: []RevocationEventEntry{}, Total: totalCount}, nil
	}
	allEntries = allEntries[offset:]
	if limit > 0 && limit < len(allEntries) {
		allEntries = allEntries[:limit]
	}

	return &RevocationEventResult{
		Events: allEntries,
		Total:  totalCount,
	}, nil
}

// getEventsWithEmailFilter fetches all matching logs and filters by email in-memory.
func (s *RevocationMonitorService) getEventsWithEmailFilter(ctx context.Context, dbFilter *repositories.AuditLogFilter, email string, limit, offset int) (*RevocationEventResult, error) {
	logs, _, err := s.auditLogRepo.List(ctx, dbFilter, 0, 0)
	if err != nil {
		return nil, err
	}

	entries := filterByEmail(toEventEntries(logs), email)
	total := len(entries)

	if offset >= len(entries) {
		return &RevocationEventResult{Events: []RevocationEventEntry{}, Total: total}, nil
	}
	entries = entries[offset:]
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}

	return &RevocationEventResult{
		Events: entries,
		Total:  total,
	}, nil
}

// GetEventByID returns a single revocation event by its audit log ID.
// Returns (nil, nil) if the event doesn't exist or isn't a revocation event.
func (s *RevocationMonitorService) GetEventByID(ctx context.Context, id string) (*RevocationEventEntry, error) {
	log, err := s.auditLogRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if log == nil {
		return nil, nil
	}
	if !strings.HasPrefix(string(log.Action), "revocation.") {
		return nil, nil
	}

	entry := auditLogToEntry(log)
	return &entry, nil
}

// RetryEvent re-publishes a failed revocation event to NATS for reprocessing.
func (s *RevocationMonitorService) RetryEvent(ctx context.Context, id string) error {
	entry, err := s.GetEventByID(ctx, id)
	if err != nil {
		return err
	}
	if entry == nil {
		return ErrEventNotFound
	}
	if entry.Action != string(models.AuditActionRevocationFailed) {
		return ErrEventNotFailed
	}
	if s.publisher == nil {
		return ErrPublisherNotAvailable
	}

	// Get the original audit log to retrieve UserID
	log, err := s.auditLogRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	userID := ""
	if log.UserID != nil {
		userID = *log.UserID
	}

	event := models.RevocationEvent{
		UserID:        userID,
		RoleID:        entry.RoleID,
		ApplicationID: entry.ApplicationID,
		UserEmail:     entry.UserEmail,
		Action:        "revoke",
	}

	if err := s.publisher.PublishRevocation(ctx, event); err != nil {
		return err
	}

	auditLog := models.NewAuditLog(log.UserID, models.AuditActionRevocationQueued, models.ResourceTypeRevocationTask, nil)
	auditLog.WithMetadata(map[string]any{
		"retry_of":         id,
		"user_email":       entry.UserEmail,
		"application_id":   entry.ApplicationID,
		"application_name": entry.ApplicationName,
		"role_id":          entry.RoleID,
	})
	return s.auditLogRepo.Create(ctx, auditLog)
}

// ResolveEvent marks a failed revocation event as manually resolved.
func (s *RevocationMonitorService) ResolveEvent(ctx context.Context, id string) error {
	entry, err := s.GetEventByID(ctx, id)
	if err != nil {
		return err
	}
	if entry == nil {
		return ErrEventNotFound
	}
	if entry.Action != string(models.AuditActionRevocationFailed) {
		return ErrEventNotFailed
	}

	// Get the original audit log to retrieve UserID
	log, err := s.auditLogRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	auditLog := models.NewAuditLog(log.UserID, models.AuditActionRevocationResolved, models.ResourceTypeRevocationTask, nil)
	auditLog.WithMetadata(map[string]any{
		"resolved_event":   id,
		"user_email":       entry.UserEmail,
		"application_id":   entry.ApplicationID,
		"application_name": entry.ApplicationName,
		"role_id":          entry.RoleID,
	})
	return s.auditLogRepo.Create(ctx, auditLog)
}

// checkNatsHealth reports whether the NATS JetStream connection is healthy.
func (s *RevocationMonitorService) checkNatsHealth(ctx context.Context) bool {
	if s.js == nil {
		return false
	}
	healthCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err := s.js.AccountInfo(healthCtx)
	return err == nil
}

// toEventEntries converts a slice of audit logs to event entries.
func toEventEntries(logs []*models.AuditLog) []RevocationEventEntry {
	entries := make([]RevocationEventEntry, 0, len(logs))
	for _, l := range logs {
		entries = append(entries, auditLogToEntry(l))
	}
	return entries
}

// auditLogToEntry converts a single audit log to a RevocationEventEntry.
func auditLogToEntry(log *models.AuditLog) RevocationEventEntry {
	entry := RevocationEventEntry{
		ID:        log.ID,
		Action:    string(log.Action),
		CreatedAt: log.CreatedAt,
	}
	parseRevocationMetadata(json.RawMessage(log.Metadata), &entry)
	return entry
}

// filterByEmail returns only entries whose UserEmail matches the given address.
func filterByEmail(entries []RevocationEventEntry, email string) []RevocationEventEntry {
	var filtered []RevocationEventEntry
	for _, e := range entries {
		if strings.EqualFold(e.UserEmail, email) {
			filtered = append(filtered, e)
		}
	}
	return filtered
}

// parseRevocationMetadata extracts known fields from the JSON metadata into the entry.
func parseRevocationMetadata(raw json.RawMessage, entry *RevocationEventEntry) {
	if len(raw) == 0 {
		return
	}

	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return
	}

	if v, ok := data["user_email"].(string); ok {
		entry.UserEmail = v
	}
	if v, ok := data["application_id"].(string); ok {
		entry.ApplicationID = v
	}
	if v, ok := data["application_name"].(string); ok {
		entry.ApplicationName = v
	}
	if v, ok := data["role_id"].(string); ok {
		entry.RoleID = v
	}
	if v, ok := data["google_group_email"].(string); ok {
		entry.GoogleGroupEmail = v
	}
	if v, ok := data["error"].(string); ok {
		entry.Error = v
	}
	if v, ok := data["reason"].(string); ok {
		entry.Reason = v
	}
	if v, ok := data["attempts"].(float64); ok {
		entry.Attempts = int(v)
	}
}
