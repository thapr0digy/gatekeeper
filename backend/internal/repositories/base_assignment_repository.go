package repositories

import (
	"context"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// BaseAssignmentFilter contains filters for listing base assignments.
type BaseAssignmentFilter struct {
	ApplicationID   *string
	AssignmentType  models.AssignmentType
	AssignmentValue string
}

// BaseAssignmentRepository defines the interface for base assignment data access.
type BaseAssignmentRepository interface {
	Create(ctx context.Context, assignment *models.BaseApplicationAssignment) error
	GetByID(ctx context.Context, id string) (*models.BaseApplicationAssignment, error)
	Update(ctx context.Context, assignment *models.BaseApplicationAssignment) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter *BaseAssignmentFilter) ([]*models.BaseApplicationAssignment, error)
	GetByApplicationID(ctx context.Context, appID string) ([]*models.BaseApplicationAssignment, error)
	GetMatchingAssignments(ctx context.Context, jobTitle, department string) ([]*models.BaseApplicationAssignment, error)
	GetByApplicationAndCriteria(ctx context.Context, appID string, assignmentType models.AssignmentType, value string) (*models.BaseApplicationAssignment, error)
}

// baseAssignmentRepository implements BaseAssignmentRepository using GORM.
type baseAssignmentRepository struct {
	db *gorm.DB
}

// NewBaseAssignmentRepository creates a new BaseAssignmentRepository.
func NewBaseAssignmentRepository(db *gorm.DB) BaseAssignmentRepository {
	return &baseAssignmentRepository{db: db}
}

func (r *baseAssignmentRepository) Create(ctx context.Context, assignment *models.BaseApplicationAssignment) error {
	return r.db.WithContext(ctx).Create(assignment).Error
}

func (r *baseAssignmentRepository) GetByID(ctx context.Context, id string) (*models.BaseApplicationAssignment, error) {
	var assignment models.BaseApplicationAssignment
	err := r.db.WithContext(ctx).
		Preload("Application").
		Preload("Assigner").
		First(&assignment, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &assignment, nil
}

func (r *baseAssignmentRepository) Update(ctx context.Context, assignment *models.BaseApplicationAssignment) error {
	return r.db.WithContext(ctx).Save(assignment).Error
}

func (r *baseAssignmentRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.BaseApplicationAssignment{}, "id = ?", id).Error
}

func (r *baseAssignmentRepository) List(ctx context.Context, filter *BaseAssignmentFilter) ([]*models.BaseApplicationAssignment, error) {
	var assignments []*models.BaseApplicationAssignment
	query := r.db.WithContext(ctx).Preload("Application")

	if filter != nil {
		if filter.ApplicationID != nil {
			query = query.Where("application_id = ?", *filter.ApplicationID)
		}
		if filter.AssignmentType != "" {
			query = query.Where("assignment_type = ?", filter.AssignmentType)
		}
		if filter.AssignmentValue != "" {
			query = query.Where("assignment_value = ?", filter.AssignmentValue)
		}
	}

	err := query.Find(&assignments).Error
	return assignments, err
}

func (r *baseAssignmentRepository) GetByApplicationID(ctx context.Context, appID string) ([]*models.BaseApplicationAssignment, error) {
	var assignments []*models.BaseApplicationAssignment
	err := r.db.WithContext(ctx).
		Where("application_id = ?", appID).
		Find(&assignments).Error
	return assignments, err
}

// GetMatchingAssignments returns all base assignments that match either the job title or department.
func (r *baseAssignmentRepository) GetMatchingAssignments(ctx context.Context, jobTitle, department string) ([]*models.BaseApplicationAssignment, error) {
	var assignments []*models.BaseApplicationAssignment
	err := r.db.WithContext(ctx).
		Preload("Application").
		Where("(assignment_type = ? AND assignment_value = ?) OR (assignment_type = ? AND assignment_value = ?)",
			models.AssignmentTypeJobTitle, jobTitle,
			models.AssignmentTypeDepartment, department).
		Find(&assignments).Error
	return assignments, err
}

func (r *baseAssignmentRepository) GetByApplicationAndCriteria(ctx context.Context, appID string, assignmentType models.AssignmentType, value string) (*models.BaseApplicationAssignment, error) {
	var assignment models.BaseApplicationAssignment
	err := r.db.WithContext(ctx).
		Where("application_id = ? AND assignment_type = ? AND assignment_value = ?", appID, assignmentType, value).
		First(&assignment).Error
	if err != nil {
		return nil, err
	}
	return &assignment, nil
}
