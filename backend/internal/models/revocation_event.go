package models

import "time"

// RevocationEvent is the payload published to NATS JetStream for revocation processing.
type RevocationEvent struct {
	UserID        string    `json:"user_id"`
	RoleID        string    `json:"role_id"`
	ApplicationID string    `json:"application_id"`
	UserEmail     string    `json:"user_email"`
	Action        string    `json:"action"`
	PublishedAt   time.Time `json:"published_at"`
}
