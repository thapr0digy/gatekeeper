package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestApplication_OwnerValidation(t *testing.T) {
	app := &Application{
		Name:     "Test App",
		OwnerIDs: []string{"user1", "user2"},
	}

	// Test validation passes with multiple owners
	err := app.Validate()
	assert.NoError(t, err)

	// Test validation fails with no owners
	app.OwnerIDs = []string{}
	err = app.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least one owner required")
}
