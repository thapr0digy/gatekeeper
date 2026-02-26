package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/natsconn"
)

// RevocationConsumerMappingRepo provides group mapping lookups for revocation processing.
type RevocationConsumerMappingRepo interface {
	GetByApplicationRole(ctx context.Context, applicationID, roleID string) (*models.ApplicationGroupMapping, error)
}

// RevocationConsumerUserRoleRepo provides provisioning status updates for revocation processing.
type RevocationConsumerUserRoleRepo interface {
	UpdateProvisioningStatus(ctx context.Context, userID, roleID, status string) error
}

// RevocationConsumerAuditRepo provides audit log creation for revocation processing.
type RevocationConsumerAuditRepo interface {
	Create(ctx context.Context, log *models.AuditLog) error
}

// RevocationConsumer processes revocation events from the NATS JetStream
// revocation stream and removes users from Google Workspace groups.
type RevocationConsumer struct {
	groupSvc     TerraformGroupService
	mappingRepo  RevocationConsumerMappingRepo
	auditRepo    RevocationConsumerAuditRepo
	userRoleRepo RevocationConsumerUserRoleRepo

	consumerCtx jetstream.ConsumeContext
	stopOnce    sync.Once
}

// NewRevocationConsumer creates a RevocationConsumer with the required dependencies.
func NewRevocationConsumer(
	groupSvc TerraformGroupService,
	mappingRepo RevocationConsumerMappingRepo,
	auditRepo RevocationConsumerAuditRepo,
	userRoleRepo RevocationConsumerUserRoleRepo,
) *RevocationConsumer {
	return &RevocationConsumer{
		groupSvc:     groupSvc,
		mappingRepo:  mappingRepo,
		auditRepo:    auditRepo,
		userRoleRepo: userRoleRepo,
	}
}

// Start initializes the NATS JetStream stream and consumer, then begins
// processing revocation messages.
func (c *RevocationConsumer) Start(js jetstream.JetStream) error {
	ctx := context.Background()

	stream, err := js.CreateOrUpdateStream(ctx, natsconn.RevocationStreamConfig())
	if err != nil {
		return fmt.Errorf("create revocation stream: %w", err)
	}

	consumer, err := stream.CreateOrUpdateConsumer(ctx, natsconn.RevocationConsumerConfig())
	if err != nil {
		return fmt.Errorf("create revocation consumer: %w", err)
	}

	cctx, err := consumer.Consume(c.messageHandler)
	if err != nil {
		return fmt.Errorf("start consuming: %w", err)
	}

	c.consumerCtx = cctx
	log.Println("Revocation consumer started")
	return nil
}

// Stop gracefully stops the consumer. Safe to call multiple times.
func (c *RevocationConsumer) Stop() {
	c.stopOnce.Do(func() {
		if c.consumerCtx != nil {
			c.consumerCtx.Stop()
		}
		log.Println("Revocation consumer stopped")
	})
}

func (c *RevocationConsumer) messageHandler(msg jetstream.Msg) {
	ctx := context.Background()

	var event models.RevocationEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		log.Printf("Failed to unmarshal revocation event: %v", err)
		msg.Term()
		return
	}

	log.Printf("Processing revocation: user=%s app=%s action=%s",
		event.UserEmail, event.ApplicationID, event.Action)

	if err := c.handleEvent(ctx, event); err != nil {
		log.Printf("Revocation failed for user=%s: %v", event.UserEmail, err)

		metadata, _ := msg.Metadata()
		if metadata != nil && int(metadata.NumDelivered) >= natsconn.MaxDeliverAttempts {
			c.createFailedAudit(ctx, event, err.Error(), int(metadata.NumDelivered))
			msg.Term()
			return
		}

		msg.Nak()
		return
	}

	msg.Ack()
}

func (c *RevocationConsumer) handleEvent(ctx context.Context, event models.RevocationEvent) error {
	mapping, err := c.mappingRepo.GetByApplicationRole(ctx, event.ApplicationID, event.RoleID)
	if err != nil {
		return fmt.Errorf("no group mapping for app=%s role=%s: %w", event.ApplicationID, event.RoleID, err)
	}

	if err := c.groupSvc.RemoveUserFromGroup(ctx, event.UserEmail, mapping.GoogleGroupEmail); err != nil {
		return err
	}

	if err := c.userRoleRepo.UpdateProvisioningStatus(ctx, event.UserID, event.RoleID, "revoked"); err != nil {
		log.Printf("Failed to update provisioning status: %v", err)
	}

	completedAudit := models.NewAuditLog(
		&event.UserID,
		models.AuditActionRevocationCompleted,
		models.ResourceTypeRevocationTask,
		&event.RoleID,
	).WithMetadata(map[string]any{
		"application_id":     event.ApplicationID,
		"role_id":            event.RoleID,
		"user_email":         event.UserEmail,
		"google_group_email": mapping.GoogleGroupEmail,
	})
	if err := c.auditRepo.Create(ctx, completedAudit); err != nil {
		log.Printf("Failed to create completion audit log: %v", err)
	}

	log.Printf("Revocation completed: user=%s group=%s", event.UserEmail, mapping.GoogleGroupEmail)
	return nil
}

func (c *RevocationConsumer) createFailedAudit(ctx context.Context, event models.RevocationEvent, errMsg string, attempts int) {
	failedAudit := models.NewAuditLog(
		&event.UserID,
		models.AuditActionRevocationFailed,
		models.ResourceTypeRevocationTask,
		&event.RoleID,
	).WithMetadata(map[string]any{
		"application_id": event.ApplicationID,
		"role_id":        event.RoleID,
		"user_email":     event.UserEmail,
		"error":          errMsg,
		"attempts":       attempts,
	})
	if err := c.auditRepo.Create(ctx, failedAudit); err != nil {
		log.Printf("Failed to create failure audit log: %v", err)
	}
}
