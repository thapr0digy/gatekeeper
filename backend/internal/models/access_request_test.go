package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAccessRequest_IsOwnerOf_MultipleOwners(t *testing.T) {
	app := &Application{
		OwnerIDs: []string{"owner1", "owner2", "owner3"},
	}
	role := Role{Application: app}
	request := &AccessRequest{Role: role}

	assert.True(t, request.IsOwnerOf("owner1"))
	assert.True(t, request.IsOwnerOf("owner2"))
	assert.True(t, request.IsOwnerOf("owner3"))
	assert.False(t, request.IsOwnerOf("not-owner"))
}

func TestAccessRequest_IsOwnerOf_NoOwners(t *testing.T) {
	app := &Application{
		OwnerIDs: []string{},
	}
	role := Role{Application: app}
	request := &AccessRequest{Role: role}

	assert.False(t, request.IsOwnerOf("anyone"))
}

func TestAccessRequest_IsOwnerOf_NilApplication(t *testing.T) {
	role := Role{Application: nil}
	request := &AccessRequest{Role: role}

	assert.False(t, request.IsOwnerOf("anyone"))
}

func TestAccessRequest_IsOwnerOf_NilRole(t *testing.T) {
	request := &AccessRequest{Role: Role{}}

	assert.False(t, request.IsOwnerOf("anyone"))
}

func TestAccessRequest_CanBeReviewedBy_WithMultipleOwners(t *testing.T) {
	app := &Application{
		OwnerIDs: []string{"owner1", "owner2"},
	}
	role := Role{Application: app}
	request := &AccessRequest{
		Role:        role,
		Status:      "pending",
		OwnerStatus: "pending",
	}

	// Create a mock user - only the ID is used in the method
	user1 := &User{ID: "owner1"}
	user2 := &User{ID: "owner2"}
	userNonOwner := &User{ID: "not-owner"}

	// Both owners should be able to review
	assert.True(t, request.CanBeReviewedBy(user1, false))
	assert.True(t, request.CanBeReviewedBy(user2, false))

	// Non-owner should not be able to review
	assert.False(t, request.CanBeReviewedBy(userNonOwner, false))
}
