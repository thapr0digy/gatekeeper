package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/natsconn"
)

type natsRevocationPublisher struct {
	js jetstream.JetStream
}

func NewNatsRevocationPublisher(js jetstream.JetStream) RevocationPublisher {
	return &natsRevocationPublisher{js: js}
}

func (p *natsRevocationPublisher) PublishRevocation(ctx context.Context, event models.RevocationEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal revocation event: %w", err)
	}

	_, err = p.js.Publish(ctx, natsconn.SubjectRemoveGroup, data)
	if err != nil {
		return fmt.Errorf("publish revocation event: %w", err)
	}

	return nil
}
