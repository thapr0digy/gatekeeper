package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RequestStatus represents the status of an access request.
type RequestStatus string

const (
	RequestStatusPending  RequestStatus = "pending"
	RequestStatusApproved RequestStatus = "approved"
	RequestStatusRejected RequestStatus = "rejected"
	RequestStatusRevoked  RequestStatus = "revoked"
	RequestStatusExpired  RequestStatus = "expired"
)

// ApprovalStatus represents the status of a single approval (manager or owner).
type ApprovalStatus string

const (
	ApprovalStatusPending  ApprovalStatus = "pending"
	ApprovalStatusApproved ApprovalStatus = "approved"
	ApprovalStatusRejected ApprovalStatus = "rejected"
)

// AccessRequest represents a user's request for access to an application.
type AccessRequest struct {
	ID            string        `json:"id" gorm:"type:uuid;primaryKey"`
	RequesterID   string        `json:"requester_id" gorm:"type:uuid;not null;index"`
	Requester     User          `json:"requester,omitempty" gorm:"foreignKey:RequesterID"`
	ApplicationID string        `json:"application_id" gorm:"type:uuid;not null;index"`
	Application   Application   `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	RoleID        string        `json:"role_id" gorm:"type:uuid;not null;index"`
	Role          Role          `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Status        RequestStatus `json:"status" gorm:"default:'pending'"`
	Justification string        `json:"justification" gorm:"not null"`
	RequestedAt   time.Time     `json:"requested_at" gorm:"autoCreateTime"`
	ExpiresAt     *time.Time    `json:"expires_at"`

	// Manager approval tracking
	ManagerStatus     ApprovalStatus `json:"manager_status" gorm:"default:'pending'"`
	ManagerReviewedBy *string        `json:"manager_reviewed_by" gorm:"type:uuid"`
	ManagerReviewer   *User          `json:"manager_reviewer,omitempty" gorm:"foreignKey:ManagerReviewedBy"`
	ManagerReviewedAt *time.Time     `json:"manager_reviewed_at"`
	ManagerNotes      string         `json:"manager_notes"`

	// System owner approval tracking
	OwnerStatus     ApprovalStatus `json:"owner_status" gorm:"default:'pending'"`
	OwnerReviewedBy *string        `json:"owner_reviewed_by" gorm:"type:uuid"`
	OwnerReviewer   *User          `json:"owner_reviewer,omitempty" gorm:"foreignKey:OwnerReviewedBy"`
	OwnerReviewedAt *time.Time     `json:"owner_reviewed_at"`
	OwnerNotes      string         `json:"owner_notes"`

	// Rejection message shown to user
	RejectionMessage string `json:"rejection_message"`

	// Legacy fields (kept for backwards compatibility)
	ReviewedAt  *time.Time `json:"reviewed_at"`
	ReviewedBy  *string    `json:"reviewed_by" gorm:"type:uuid"`
	Reviewer    *User      `json:"reviewer,omitempty" gorm:"foreignKey:ReviewedBy"`
	ReviewNotes string     `json:"review_notes"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate generates a UUID before creating a new access request.
func (ar *AccessRequest) BeforeCreate(tx *gorm.DB) error {
	if ar.ID == "" {
		ar.ID = uuid.New().String()
	}
	return nil
}

// IsPending returns true if the request is still pending.
func (ar *AccessRequest) IsPending() bool {
	return ar.Status == RequestStatusPending
}

// IsApproved returns true if the request has been approved.
func (ar *AccessRequest) IsApproved() bool {
	return ar.Status == RequestStatusApproved
}

// IsRejected returns true if the request has been rejected.
func (ar *AccessRequest) IsRejected() bool {
	return ar.Status == RequestStatusRejected
}

// CanBeReviewedBy returns true if the given user can review this request.
func (ar *AccessRequest) CanBeReviewedBy(user *User, isAdmin bool) bool {
	if !ar.IsPending() {
		return false
	}

	// Admins can review any request
	if isAdmin {
		return true
	}

	// Check if user is the manager and manager approval is still pending
	if ar.ManagerStatus == ApprovalStatusPending {
		if ar.Requester.ManagerID != nil && *ar.Requester.ManagerID == user.ID {
			return true
		}
	}

	// Check if user is the system owner and owner approval is still pending
	if ar.OwnerStatus == ApprovalStatusPending {
		if ar.IsOwnerOf(user.ID) {
			return true
		}
	}

	return false
}

// IsManagerOf returns true if the given user is the manager of the requester.
func (ar *AccessRequest) IsManagerOf(userID string) bool {
	return ar.Requester.ManagerID != nil && *ar.Requester.ManagerID == userID
}

// IsOwnerOf returns true if the given user is the owner of the application.
func (ar *AccessRequest) IsOwnerOf(userID string) bool {
	if ar.Role.Application == nil {
		return false
	}

	for _, ownerID := range ar.Role.Application.OwnerIDs {
		if ownerID == userID {
			return true
		}
	}
	return false
}

// NeedsManagerApproval returns true if manager approval is still needed.
func (ar *AccessRequest) NeedsManagerApproval() bool {
	// No manager means no manager approval needed
	if ar.Requester.ManagerID == nil {
		return false
	}
	return ar.ManagerStatus == ApprovalStatusPending
}

// NeedsOwnerApproval returns true if owner approval is still needed.
func (ar *AccessRequest) NeedsOwnerApproval() bool {
	// No owners means no owner approval needed
	if len(ar.Role.Application.OwnerIDs) == 0 {
		return false
	}
	return ar.OwnerStatus == ApprovalStatusPending
}

// UpdateOverallStatus updates the overall status based on manager and owner approvals.
func (ar *AccessRequest) UpdateOverallStatus() {
	// If either is rejected, overall status is rejected
	if ar.ManagerStatus == ApprovalStatusRejected || ar.OwnerStatus == ApprovalStatusRejected {
		ar.Status = RequestStatusRejected
		return
	}

	// Determine what approvals are needed
	needsManager := ar.Requester.ManagerID != nil
	needsOwner := len(ar.Role.Application.OwnerIDs) > 0

	managerOK := !needsManager || ar.ManagerStatus == ApprovalStatusApproved
	ownerOK := !needsOwner || ar.OwnerStatus == ApprovalStatusApproved

	// If both are approved (or not needed), overall status is approved
	if managerOK && ownerOK {
		ar.Status = RequestStatusApproved
		return
	}

	// Otherwise still pending
	ar.Status = RequestStatusPending
}
