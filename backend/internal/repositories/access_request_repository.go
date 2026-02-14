package repositories

import (
	"context"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// AccessRequestFilter contains filters for listing access requests.
type AccessRequestFilter struct {
	Status      models.RequestStatus
	RequesterID *string
	RoleID      *string
}

// AccessRequestRepository defines the interface for access request data access.
type AccessRequestRepository interface {
	Create(ctx context.Context, request *models.AccessRequest) error
	GetByID(ctx context.Context, id string) (*models.AccessRequest, error)
	Update(ctx context.Context, request *models.AccessRequest) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter *AccessRequestFilter, page, perPage int) ([]*models.AccessRequest, int, error)
	GetByRequester(ctx context.Context, requesterID string) ([]*models.AccessRequest, error)
	GetPendingForApprover(ctx context.Context, approverID string) ([]*models.AccessRequest, error)
	FindPendingByOwner(ctx context.Context, userID string) ([]*models.AccessRequest, error)
	FindByOwnerStatus(ctx context.Context, userID string, status models.ApprovalStatus) ([]*models.AccessRequest, error)
	LoadAssociations(ctx context.Context, request *models.AccessRequest) error
}

// accessRequestRepository implements AccessRequestRepository using GORM.
type accessRequestRepository struct {
	db *gorm.DB
}

// NewAccessRequestRepository creates a new AccessRequestRepository.
func NewAccessRequestRepository(db *gorm.DB) AccessRequestRepository {
	return &accessRequestRepository{db: db}
}

func (r *accessRequestRepository) Create(ctx context.Context, request *models.AccessRequest) error {
	return r.db.WithContext(ctx).Create(request).Error
}

func (r *accessRequestRepository) GetByID(ctx context.Context, id string) (*models.AccessRequest, error) {
	var request models.AccessRequest
	err := r.db.WithContext(ctx).
		Preload("Requester").
		Preload("Role").
		Preload("Role.Application").
		Preload("Reviewer").
		Preload("ManagerReviewer").
		Preload("OwnerReviewer").
		First(&request, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &request, nil
}

func (r *accessRequestRepository) Update(ctx context.Context, request *models.AccessRequest) error {
	return r.db.WithContext(ctx).Save(request).Error
}

func (r *accessRequestRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.AccessRequest{}, "id = ?", id).Error
}

func (r *accessRequestRepository) List(ctx context.Context, filter *AccessRequestFilter, page, perPage int) ([]*models.AccessRequest, int, error) {
	var requests []*models.AccessRequest
	query := r.db.WithContext(ctx).Model(&models.AccessRequest{})

	if filter != nil {
		if filter.Status != "" {
			query = query.Where("status = ?", filter.Status)
		}
		if filter.RequesterID != nil {
			query = query.Where("requester_id = ?", *filter.RequesterID)
		}
		if filter.RoleID != nil {
			query = query.Where("role_id = ?", *filter.RoleID)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	err := query.
		Preload("Requester").
		Preload("Role").
		Preload("Role.Application").
		Order("requested_at DESC").
		Offset(offset).
		Limit(perPage).
		Find(&requests).Error
	return requests, int(total), err
}

func (r *accessRequestRepository) GetByRequester(ctx context.Context, requesterID string) ([]*models.AccessRequest, error) {
	var requests []*models.AccessRequest
	err := r.db.WithContext(ctx).
		Preload("Role").
		Preload("Role.Application").
		Preload("Requester").
		Preload("ManagerReviewer").
		Preload("OwnerReviewer").
		Where("requester_id = ?", requesterID).
		Order("requested_at DESC").
		Find(&requests).Error
	return requests, err
}

func (r *accessRequestRepository) GetPendingForApprover(ctx context.Context, approverID string) ([]*models.AccessRequest, error) {
	var requests []*models.AccessRequest

	// Get requests where:
	// 1. Overall status is pending AND
	// 2. Either:
	//    a. User is the manager AND manager_status is pending
	//    b. User is in the application owners array AND owner_status is pending
	err := r.db.WithContext(ctx).
		Preload("Requester").
		Preload("Role").
		Preload("Role.Application").
		Preload("ManagerReviewer").
		Preload("OwnerReviewer").
		Joins("JOIN users ON users.id = access_requests.requester_id").
		Joins("JOIN roles ON roles.id = access_requests.role_id").
		Joins("JOIN applications ON applications.id = roles.application_id").
		Where("access_requests.status = ?", models.RequestStatusPending).
		Where(`(
			(users.manager_id = ? AND access_requests.manager_status = ?)
			OR
			(? = ANY(applications.owner_ids) AND access_requests.owner_status = ?)
		)`, approverID, models.ApprovalStatusPending, approverID, models.ApprovalStatusPending).
		Order("access_requests.requested_at DESC").
		Find(&requests).Error

	return requests, err
}

// FindPendingByOwner returns all pending access requests where the user is an application owner.
func (r *accessRequestRepository) FindPendingByOwner(ctx context.Context, userID string) ([]*models.AccessRequest, error) {
	var requests []*models.AccessRequest

	err := r.db.WithContext(ctx).
		Preload("Requester").
		Preload("Role").
		Preload("Role.Application").
		Joins("JOIN roles ON access_requests.role_id = roles.id").
		Joins("JOIN applications ON roles.application_id = applications.id").
		Where("access_requests.status = ?", models.RequestStatusPending).
		Where("access_requests.owner_status = ?", models.ApprovalStatusPending).
		Where("? = ANY(applications.owner_ids)", userID).
		Order("access_requests.requested_at DESC").
		Find(&requests).Error

	return requests, err
}

// FindByOwnerStatus returns all access requests where the user is an application owner with the given owner status.
func (r *accessRequestRepository) FindByOwnerStatus(ctx context.Context, userID string, status models.ApprovalStatus) ([]*models.AccessRequest, error) {
	var requests []*models.AccessRequest

	err := r.db.WithContext(ctx).
		Preload("Requester").
		Preload("Role").
		Preload("Role.Application").
		Joins("JOIN roles ON access_requests.role_id = roles.id").
		Joins("JOIN applications ON roles.application_id = applications.id").
		Where("? = ANY(applications.owner_ids)", userID).
		Where("access_requests.owner_status = ?", status).
		Order("access_requests.requested_at DESC").
		Find(&requests).Error

	return requests, err
}

// LoadAssociations loads all related data for an access request.
func (r *accessRequestRepository) LoadAssociations(ctx context.Context, request *models.AccessRequest) error {
	return r.db.WithContext(ctx).
		Preload("Requester").
		Preload("Role").
		Preload("Role.Application").
		Preload("Role.Application.Owners").
		Preload("ManagerReviewer").
		Preload("OwnerReviewer").
		First(request, "id = ?", request.ID).Error
}
