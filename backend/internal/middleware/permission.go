package middleware

import (
	"context"
	"net/http"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// PermissionMiddleware provides middleware for checking granular permissions.
type PermissionMiddleware struct {
	permissionService *services.PermissionService
}

// NewPermissionMiddleware creates a new PermissionMiddleware.
func NewPermissionMiddleware(permissionService *services.PermissionService) *PermissionMiddleware {
	return &PermissionMiddleware{
		permissionService: permissionService,
	}
}

// RequirePermission returns middleware that checks if the authenticated user has the specified permission.
func (pm *PermissionMiddleware) RequirePermission(permission models.Permission, scope models.PermissionScope, resourceIDExtractor func(*http.Request) *string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				response.Unauthorized(w, "user not authenticated")
				return
			}

			// Extract resource ID if extractor provided
			var resourceID *string
			if resourceIDExtractor != nil {
				resourceID = resourceIDExtractor(r)
			}

			// Check permission
			result, err := pm.permissionService.HasPermission(r.Context(), userID, permission, scope, resourceID)
			if err != nil {
				response.InternalServerError(w, "failed to check permissions")
				return
			}

			if !result.HasPermission {
				response.Forbidden(w, "insufficient permissions")
				return
			}

			// Add permission check result to context for debugging
			ctx := context.WithValue(r.Context(), "permission_check_result", result)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
	}
}

// RequireGlobalPermission returns middleware that checks for a global permission.
func (pm *PermissionMiddleware) RequireGlobalPermission(permission models.Permission) func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequirePermission(permission, models.ScopeGlobal, nil)
}

// RequireApplicationPermission returns middleware that checks for an application-scoped permission.
func (pm *PermissionMiddleware) RequireApplicationPermission(permission models.Permission) func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequirePermission(permission, models.ScopeApplication, func(r *http.Request) *string {
		appID := r.PathValue("id")
		if appID == "" {
			return nil
		}
		return &appID
	})
}

// RequireRolePermission returns middleware that checks for a role-scoped permission.
func (pm *PermissionMiddleware) RequireRolePermission(permission models.Permission) func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequirePermission(permission, models.ScopeRole, func(r *http.Request) *string {
		roleID := r.PathValue("id")
		if roleID == "" {
			return nil
		}
		return &roleID
	})
}

// RequireUserPermission returns middleware that checks for a user-scoped permission.
func (pm *PermissionMiddleware) RequireUserPermission(permission models.Permission) func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequirePermission(permission, models.ScopeUser, func(r *http.Request) *string {
		userID := r.PathValue("id")
		if userID == "" {
			return nil
		}
		return &userID
	})
}

// RequireWorkspacePermission returns middleware that checks for workspace permissions.
func (pm *PermissionMiddleware) RequireWorkspacePermission(permission models.Permission) func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequireGlobalPermission(permission)
}

// RequireAnyPermission returns middleware that checks if the user has any of the specified permissions.
func (pm *PermissionMiddleware) RequireAnyPermission(permissions []models.Permission, scope models.PermissionScope, resourceIDExtractor func(*http.Request) *string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				response.Unauthorized(w, "user not authenticated")
				return
			}

			// Extract resource ID if extractor provided
			var resourceID *string
			if resourceIDExtractor != nil {
				resourceID = resourceIDExtractor(r)
			}

			// Check each permission until one is found
			for _, permission := range permissions {
				result, err := pm.permissionService.HasPermission(r.Context(), userID, permission, scope, resourceID)
				if err != nil {
					continue // Log error and continue checking other permissions
				}

				if result.HasPermission {
					// Add permission check result to context
					ctx := context.WithValue(r.Context(), "permission_check_result", result)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}

			response.Forbidden(w, "insufficient permissions")
		}
	}
}

// RequireOwnerOrPermission returns middleware that allows access if the user owns the resource OR has the specified permission.
func (pm *PermissionMiddleware) RequireOwnerOrPermission(permission models.Permission, ownerIDExtractor func(*http.Request) *string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				response.Unauthorized(w, "user not authenticated")
				return
			}

			// Check if user owns the resource
			if ownerIDExtractor != nil {
				ownerID := ownerIDExtractor(r)
				if ownerID != nil && *ownerID == userID {
					next.ServeHTTP(w, r)
					return
				}
			}

			// Check permission
			result, err := pm.permissionService.HasPermission(r.Context(), userID, permission, models.ScopeGlobal, nil)
			if err != nil {
				response.InternalServerError(w, "failed to check permissions")
				return
			}

			if !result.HasPermission {
				response.Forbidden(w, "insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		}
	}
}

// CheckPermission is a helper function to check permissions in handlers without middleware.
func (pm *PermissionMiddleware) CheckPermission(ctx context.Context, userID string, permission models.Permission, scope models.PermissionScope, resourceID *string) (*services.PermissionCheckResult, error) {
	return pm.permissionService.HasPermission(ctx, userID, permission, scope, resourceID)
}

// Convenience middleware factory functions for common permissions

// RequireSystemAdmin requires system administrator permissions.
func (pm *PermissionMiddleware) RequireSystemAdmin() func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequireGlobalPermission(models.PermissionSystemAdmin)
}

// RequireWorkspaceAdmin requires workspace administrator permissions.
func (pm *PermissionMiddleware) RequireWorkspaceAdmin() func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequireGlobalPermission(models.PermissionWorkspaceAdmin)
}

// RequireApplicationAdmin requires application administrator permissions.
func (pm *PermissionMiddleware) RequireApplicationAdmin() func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequireGlobalPermission(models.PermissionApplicationAdmin)
}

// RequireUserManagement requires user management permissions.
func (pm *PermissionMiddleware) RequireUserManagement() func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequireAnyPermission(
		[]models.Permission{models.PermissionUserAdmin, models.PermissionSystemAdmin},
		models.ScopeGlobal,
		nil,
	)
}

// RequireApplicationManagement requires application management permissions.
func (pm *PermissionMiddleware) RequireApplicationManagement() func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequireAnyPermission(
		[]models.Permission{
			models.PermissionApplicationEdit,
			models.PermissionApplicationAdmin,
			models.PermissionSystemAdmin,
		},
		models.ScopeGlobal,
		nil,
	)
}

// RequireWorkspaceSync requires workspace synchronization permissions.
func (pm *PermissionMiddleware) RequireWorkspaceSync() func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequireAnyPermission(
		[]models.Permission{
			models.PermissionWorkspaceSync,
			models.PermissionWorkspaceAdmin,
			models.PermissionSystemAdmin,
		},
		models.ScopeGlobal,
		nil,
	)
}

// RequireAuditAccess requires audit log access permissions.
func (pm *PermissionMiddleware) RequireAuditAccess() func(http.HandlerFunc) http.HandlerFunc {
	return pm.RequireAnyPermission(
		[]models.Permission{
			models.PermissionAuditLogView,
			models.PermissionAuditAdmin,
			models.PermissionSystemAdmin,
		},
		models.ScopeGlobal,
		nil,
	)
}

// Enhanced backward-compatibility functions

// RequireAdminCompat provides backward compatibility with the old IsAdmin check.
// This checks both the legacy IsAdmin flag AND the new permission system.
func RequireAdminCompat(permissionService *services.PermissionService) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r.Context())
			if !ok {
				response.Unauthorized(w, "user not authenticated")
				return
			}

			// Check new permission system first
			result, err := permissionService.HasPermission(r.Context(), userID, models.PermissionSystemAdmin, models.ScopeGlobal, nil)
			if err == nil && result.HasPermission {
				next.ServeHTTP(w, r)
				return
			}

			// Fall back to legacy admin check
			if IsAdmin(r.Context()) {
				next.ServeHTTP(w, r)
				return
			}

			response.Forbidden(w, "admin access required")
		}
	}
}

// GetPermissionCheckResult retrieves the permission check result from the request context.
func GetPermissionCheckResult(ctx context.Context) (*services.PermissionCheckResult, bool) {
	result, ok := ctx.Value("permission_check_result").(*services.PermissionCheckResult)
	return result, ok
}
