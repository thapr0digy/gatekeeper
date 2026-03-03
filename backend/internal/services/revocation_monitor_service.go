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

// RevocationMonitorService queries audit logs to provide revocation monitoring data.
type RevocationMonitorService struct {
	auditLogRepo repositories.AuditLogRepository
	js           jetstream.JetStream
}

// NewRevocationMonitorService creates a RevocationMonitorService with the given dependencies.
func NewRevocationMonitorService(auditLogRepo repositories.AuditLogRepository, js jetstream.JetStream) *RevocationMonitorService {
	return &RevocationMonitorService{
		auditLogRepo: auditLogRepo,
		js:           js,
	}
}

// revocationActions returns all revocation audit action types.
func revocationActions() []models.AuditAction {
	return []models.AuditAction{
		models.AuditActionRevocationQueued,
		models.AuditActionRevocationCompleted,
		models.AuditActionRevocationFailed,
		models.AuditActionRevocationSkipped,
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
	default:
		return ""
	}
}

// GetSummary returns aggregate revocation counts and NATS health status.
func (s *RevocationMonitorService) GetSummary(ctx context.Context) (*RevocationSummary, error) {
	summary := &RevocationSummary{}
	now := time.Now()
	last24h := now.Add(-24 * time.Hour)

	actionCounters := []struct {
		action     models.AuditAction
		totalField *int
		last24h    *int
	}{
		{models.AuditActionRevocationQueued, &summary.TotalQueued, nil},
		{models.AuditActionRevocationCompleted, &summary.TotalCompleted, &summary.CompletedLast24h},
		{models.AuditActionRevocationFailed, &summary.TotalFailed, &summary.FailedLast24h},
		{models.AuditActionRevocationSkipped, &summary.TotalSkipped, nil},
	}

	for _, ac := range actionCounters {
		_, total, err := s.auditLogRepo.List(ctx, &repositories.AuditLogFilter{
			Action: ac.action,
		}, 0, 0)
		if err != nil {
			return nil, err
		}
		*ac.totalField = int(total)

		if ac.last24h != nil {
			_, recent, err := s.auditLogRepo.List(ctx, &repositories.AuditLogFilter{
				Action:    ac.action,
				StartDate: &last24h,
			}, 0, 0)
			if err != nil {
				return nil, err
			}
			*ac.last24h = int(recent)
		}
	}

	summary.NatsConnected = s.checkNatsHealth(ctx)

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

// checkNatsHealth reports whether the NATS JetStream connection is healthy.
func (s *RevocationMonitorService) checkNatsHealth(ctx context.Context) bool {
	if s.js == nil {
		return false
	}
	_, err := s.js.AccountInfo(ctx)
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
	parseRevocationMetadata(log.Metadata, &entry)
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
