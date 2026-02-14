package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplicationGroupMapping_BeforeCreate_GeneratesUUID(t *testing.T) {
	mapping := &ApplicationGroupMapping{}
	err := mapping.BeforeCreate(nil)
	require.NoError(t, err)
	assert.NotEmpty(t, mapping.ID)
	assert.Len(t, mapping.ID, 36, "UUID should be 36 characters with hyphens")
}

func TestApplicationGroupMapping_BeforeCreate_PreservesExistingID(t *testing.T) {
	existingID := "existing-id-value"
	mapping := &ApplicationGroupMapping{ID: existingID}
	err := mapping.BeforeCreate(nil)
	require.NoError(t, err)
	assert.Equal(t, existingID, mapping.ID)
}

func TestApplicationGroupMapping_Validate_AcceptsValidMapping(t *testing.T) {
	mapping := &ApplicationGroupMapping{
		ApplicationID:    "app-123",
		RoleID:           "role-456",
		GoogleGroupEmail: "dev-team@example.com",
	}
	err := mapping.Validate()
	assert.NoError(t, err)
}

func TestApplicationGroupMapping_Validate_RejectsEmptyApplicationID(t *testing.T) {
	mapping := &ApplicationGroupMapping{
		ApplicationID:    "",
		RoleID:           "role-456",
		GoogleGroupEmail: "dev-team@example.com",
	}
	err := mapping.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "application_id is required")
}

func TestApplicationGroupMapping_Validate_RejectsEmptyRoleID(t *testing.T) {
	mapping := &ApplicationGroupMapping{
		ApplicationID:    "app-123",
		RoleID:           "",
		GoogleGroupEmail: "dev-team@example.com",
	}
	err := mapping.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "role_id is required")
}

func TestApplicationGroupMapping_Validate_RejectsEmptyGroupEmail(t *testing.T) {
	mapping := &ApplicationGroupMapping{
		ApplicationID:    "app-123",
		RoleID:           "role-456",
		GoogleGroupEmail: "",
	}
	err := mapping.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "google_group_email is required")
}

func TestApplicationGroupMapping_Validate_RejectsInvalidEmailFormat(t *testing.T) {
	tests := []struct {
		name  string
		email string
	}{
		{"no at sign", "not-an-email"},
		{"no domain", "user@"},
		{"no local part", "@example.com"},
		{"no dot in domain", "user@localhost"},
		{"just text no structure", "plaintext"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mapping := &ApplicationGroupMapping{
				ApplicationID:    "app-123",
				RoleID:           "role-456",
				GoogleGroupEmail: tc.email,
			}
			err := mapping.Validate()
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "google_group_email is not a valid email address")
		})
	}
}

func TestApplicationGroupMapping_TableName(t *testing.T) {
	mapping := ApplicationGroupMapping{}
	assert.Equal(t, "application_group_mappings", mapping.TableName())
}
