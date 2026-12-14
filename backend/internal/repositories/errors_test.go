package repositories

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestIsNotFound_OnlyRecordNotFoundMeansMissing(t *testing.T) {
	assert.True(t, IsNotFound(gorm.ErrRecordNotFound))
	assert.True(t, IsNotFound(fmt.Errorf("wrapped: %w", gorm.ErrRecordNotFound)))
	assert.False(t, IsNotFound(errors.New("connection reset by peer")))
	assert.False(t, IsNotFound(nil))
}
