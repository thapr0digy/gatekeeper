package natsconn

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStreamConfig(t *testing.T) {
	cfg := RevocationStreamConfig()
	assert.Equal(t, "REVOCATION", cfg.Name)
	assert.Contains(t, cfg.Subjects, "revocation.>")
}

func TestConsumerConfig(t *testing.T) {
	cfg := RevocationConsumerConfig()
	assert.Equal(t, "revocation-worker", cfg.Name)
	assert.Equal(t, 3, cfg.MaxDeliver)
	assert.Len(t, cfg.BackOff, 3)
}
