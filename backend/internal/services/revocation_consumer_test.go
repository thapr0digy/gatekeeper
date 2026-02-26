package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourorg/gatekeeper/internal/models"
)

type mockGroupSvc struct{ mock.Mock }

func (m *mockGroupSvc) AddUserToGroup(ctx context.Context, userEmail, groupEmail string) error {
	return m.Called(ctx, userEmail, groupEmail).Error(0)
}
func (m *mockGroupSvc) RemoveUserFromGroup(ctx context.Context, userEmail, groupEmail string) error {
	return m.Called(ctx, userEmail, groupEmail).Error(0)
}

type mockConsumerMappingRepo struct{ mock.Mock }

func (m *mockConsumerMappingRepo) GetByApplicationRole(ctx context.Context, appID, roleID string) (*models.ApplicationGroupMapping, error) {
	args := m.Called(ctx, appID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ApplicationGroupMapping), args.Error(1)
}

type mockConsumerUserRoleRepo struct{ mock.Mock }

func (m *mockConsumerUserRoleRepo) UpdateProvisioningStatus(ctx context.Context, userID, roleID, status string) error {
	return m.Called(ctx, userID, roleID, status).Error(0)
}

type mockConsumerAuditRepo struct{ mock.Mock }

func (m *mockConsumerAuditRepo) Create(ctx context.Context, log *models.AuditLog) error {
	return m.Called(ctx, log).Error(0)
}

func TestRevocationConsumer_HandleEvent_Success(t *testing.T) {
	groupSvc := &mockGroupSvc{}
	mappingRepo := &mockConsumerMappingRepo{}
	auditRepo := &mockConsumerAuditRepo{}
	userRoleRepo := &mockConsumerUserRoleRepo{}

	consumer := NewRevocationConsumer(groupSvc, mappingRepo, auditRepo, userRoleRepo)

	event := models.RevocationEvent{
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		UserEmail:     "user@example.com",
		Action:        "remove_group",
	}

	mappingRepo.On("GetByApplicationRole", mock.Anything, "app-1", "role-1").
		Return(&models.ApplicationGroupMapping{GoogleGroupEmail: "group@example.com"}, nil)
	groupSvc.On("RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com").Return(nil)
	userRoleRepo.On("UpdateProvisioningStatus", mock.Anything, "user-1", "role-1", "revoked").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	err := consumer.handleEvent(context.Background(), event)
	assert.NoError(t, err)
	groupSvc.AssertCalled(t, "RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com")
	userRoleRepo.AssertCalled(t, "UpdateProvisioningStatus", mock.Anything, "user-1", "role-1", "revoked")
}

func TestRevocationConsumer_HandleEvent_RetryableError(t *testing.T) {
	groupSvc := &mockGroupSvc{}
	mappingRepo := &mockConsumerMappingRepo{}
	auditRepo := &mockConsumerAuditRepo{}
	userRoleRepo := &mockConsumerUserRoleRepo{}

	consumer := NewRevocationConsumer(groupSvc, mappingRepo, auditRepo, userRoleRepo)

	event := models.RevocationEvent{
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		UserEmail:     "user@example.com",
		Action:        "remove_group",
	}

	mappingRepo.On("GetByApplicationRole", mock.Anything, "app-1", "role-1").
		Return(&models.ApplicationGroupMapping{GoogleGroupEmail: "group@example.com"}, nil)
	groupSvc.On("RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com").
		Return(&GoogleAPIError{StatusCode: 429, Message: "rate limited"})

	err := consumer.handleEvent(context.Background(), event)
	assert.Error(t, err)
	var apiErr *GoogleAPIError
	assert.ErrorAs(t, err, &apiErr)
	assert.True(t, apiErr.IsRetryable())
}
