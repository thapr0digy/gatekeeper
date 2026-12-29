package services

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

var errAuditWrite = errors.New("audit table unavailable")

// captureLog redirects the standard logger for the rest of the test and
// returns the buffer it writes to.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prevOutput, prevFlags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevOutput)
		log.SetFlags(prevFlags)
	})
	return &buf
}

type deactivationUserRepo struct {
	repositories.UserRepository
	user *models.User
}

func (r deactivationUserRepo) GetByID(context.Context, string) (*models.User, error) {
	return r.user, nil
}

func (deactivationUserRepo) Deactivate(context.Context, string) error { return nil }

type deactivationRoleRepo struct {
	repositories.RoleRepository
	roles []*models.Role
}

func (r deactivationRoleRepo) GetUserRoles(context.Context, string) ([]*models.Role, error) {
	return r.roles, nil
}

func (deactivationRoleRepo) RevokeFromUser(context.Context, string, string) error { return nil }

func TestDeactivateUser_LogsFailedAuditWritesAndStillSucceeds(t *testing.T) {
	logs := captureLog(t)
	auditRepo := &mockAuditRepo{}
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(errAuditWrite)

	svc := NewDeactivationService(
		deactivationUserRepo{user: &models.User{ID: "u1", Email: "leaver@example.com"}},
		deactivationRoleRepo{roles: []*models.Role{{ID: "r1", Name: "Viewer"}}},
		auditRepo, nil, nil,
	)

	result, err := svc.DeactivateUser(context.Background(), "u1", nil)

	require.NoError(t, err)
	assert.Equal(t, 1, result.RolesRevoked)
	auditRepo.AssertNumberOfCalls(t, "Create", 2)
	output := logs.String()
	assert.Contains(t, output, "Failed to record audit log "+string(models.AuditActionRoleRevoke))
	assert.Contains(t, output, "Failed to record audit log "+string(models.AuditActionUserDeactivate))
	assert.Equal(t, 2, strings.Count(output, errAuditWrite.Error()))
}

type pendingRollbackOperationRepo struct {
	repositories.WorkspaceRollbackOperationRepository
}

func (pendingRollbackOperationRepo) GetByID(_ context.Context, id string) (*models.WorkspaceRollbackOperation, error) {
	return &models.WorkspaceRollbackOperation{ID: id, OperationStatus: models.RollbackStatusPending}, nil
}

func (pendingRollbackOperationRepo) Update(context.Context, *models.WorkspaceRollbackOperation) error {
	return nil
}

type failingRollbackAuditRepo struct {
	repositories.WorkspaceRollbackAuditRepository
}

func (failingRollbackAuditRepo) Create(context.Context, *models.WorkspaceRollbackAuditEntry) error {
	return errAuditWrite
}

func TestApproveRollback_LogsFailedAuditWriteAndStillSucceeds(t *testing.T) {
	logs := captureLog(t)
	svc := NewWorkspaceRollbackService(nil, pendingRollbackOperationRepo{}, nil,
		failingRollbackAuditRepo{}, nil, nil, nil, nil, nil)

	err := svc.ApproveRollback(context.Background(), "op1", "approver")

	require.NoError(t, err)
	assert.Contains(t, logs.String(), errAuditWrite.Error())
}
