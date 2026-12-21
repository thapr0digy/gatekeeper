package services

import (
	"context"
	"log"

	"github.com/yourorg/gatekeeper/internal/models"
)

// auditLogWriter is the part of an audit log repository that recordAudit needs.
type auditLogWriter interface {
	Create(ctx context.Context, entry *models.AuditLog) error
}

// recordAudit writes an audit log entry. A failed write is logged and never
// fails the operation being audited (mirrors handlers.recordAudit).
func recordAudit(ctx context.Context, repo auditLogWriter, entry *models.AuditLog) {
	if err := repo.Create(ctx, entry); err != nil {
		log.Printf("Failed to record audit log %s on %s: %v", entry.Action, entry.ResourceType, err)
	}
}
