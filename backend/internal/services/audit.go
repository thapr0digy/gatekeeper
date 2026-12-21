package services

import (
	"context"
	"log"

	"github.com/yourorg/gatekeeper/internal/models"
)

// AuditLogWriter is the write-only part of an audit log repository, for
// services that only record audit entries.
type AuditLogWriter interface {
	Create(ctx context.Context, entry *models.AuditLog) error
}

// recordAudit writes an audit log entry. A failed write is logged and never
// fails the operation being audited (mirrors handlers.recordAudit).
func recordAudit(ctx context.Context, repo AuditLogWriter, entry *models.AuditLog) {
	if err := repo.Create(ctx, entry); err != nil {
		log.Printf("Failed to record audit log %s on %s: %v", entry.Action, entry.ResourceType, err)
	}
}
