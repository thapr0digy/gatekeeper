package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// WorkspaceAuthorizationService interface for checking admin access via workspace groups.
type WorkspaceAuthorizationService interface {
	CheckAdminAccess(ctx context.Context, userEmail string) (bool, error)
}

type contextKey string

const (
	UserIDKey          contextKey = "userID"
	UserEmailKey       contextKey = "userEmail"
	IsAdminKey         contextKey = "isAdmin"
	WorkspaceGroupsKey contextKey = "workspaceGroups"
)

// Claims represents the JWT claims.
type Claims struct {
	UserID          string   `json:"user_id"`
	Email           string   `json:"email"`
	IsAdmin         bool     `json:"is_admin"`         // Keep for backward compatibility
	WorkspaceGroups []string `json:"workspace_groups"` // NEW: group emails
	jwt.RegisteredClaims
}

// Auth returns middleware that validates JWT tokens.
func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tokenString string

			// Try Authorization header first, then fall back to auth_token cookie
			if authHeader := r.Header.Get("Authorization"); authHeader != "" {
				t := strings.TrimPrefix(authHeader, "Bearer ")
				if t == authHeader {
					response.Unauthorized(w, "invalid authorization header format")
					return
				}
				tokenString = t
			} else if cookie, err := r.Cookie("auth_token"); err == nil && cookie.Value != "" {
				tokenString = cookie.Value
			} else {
				response.Unauthorized(w, "missing authorization")
				return
			}

			claims := &Claims{}
			token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(jwtSecret), nil
			})

			if err != nil || !token.Valid {
				response.Unauthorized(w, "invalid or expired token")
				return
			}

			// Add user info to context
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
			ctx = context.WithValue(ctx, IsAdminKey, claims.IsAdmin)
			ctx = context.WithValue(ctx, WorkspaceGroupsKey, claims.WorkspaceGroups)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID retrieves the user ID from the request context.
func GetUserID(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}

// GetUserEmail retrieves the user email from the request context.
func GetUserEmail(ctx context.Context) (string, bool) {
	email, ok := ctx.Value(UserEmailKey).(string)
	return email, ok
}

// IsAdmin retrieves the admin status from the request context.
func IsAdmin(ctx context.Context) bool {
	isAdmin, ok := ctx.Value(IsAdminKey).(bool)
	return ok && isAdmin
}

// GetWorkspaceGroups retrieves the workspace groups from the request context.
func GetWorkspaceGroups(ctx context.Context) ([]string, bool) {
	groups, ok := ctx.Value(WorkspaceGroupsKey).([]string)
	return groups, ok
}

// RequireAdmin wraps a handler and returns 403 if the user is not an admin.
func RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return RequireAdminWithWorkspace(nil)(next)
}

// RequireAdminWithWorkspace wraps a handler and returns 403 if the user is not an admin.
// If workspaceAuthService is provided, it will also check workspace group membership.
func RequireAdminWithWorkspace(workspaceAuthService WorkspaceAuthorizationService) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Check legacy is_admin flag first (backward compatibility)
			if IsAdmin(ctx) {
				next.ServeHTTP(w, r)
				return
			}

			// If workspace authorization service is available, check group membership
			if workspaceAuthService != nil {
				userEmail, ok := GetUserEmail(ctx)
				if !ok {
					response.Forbidden(w, "admin access required")
					return
				}

				hasWorkspaceAdminAccess, err := workspaceAuthService.CheckAdminAccess(ctx, userEmail)
				if err != nil {
					// Log error but fail closed
					response.Forbidden(w, "admin access required")
					return
				}

				if hasWorkspaceAdminAccess {
					next.ServeHTTP(w, r)
					return
				}
			}

			// No admin access found
			response.Forbidden(w, "admin access required")
		}
	}
}

// RequireWorkspaceAdmin wraps a handler and returns 403 if the user is not a workspace admin.
// For now, this requires admin permissions - can be enhanced with granular permissions later.
func RequireWorkspaceAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !IsAdmin(r.Context()) {
			response.Forbidden(w, "workspace admin access required")
			return
		}
		next.ServeHTTP(w, r)
	}
}

// RequireWorkspaceSync wraps a handler and returns 403 if the user doesn't have workspace sync permissions.
// For now, this requires admin permissions - can be enhanced with granular permissions later.
func RequireWorkspaceSync(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !IsAdmin(r.Context()) {
			response.Forbidden(w, "workspace sync access required")
			return
		}
		next.ServeHTTP(w, r)
	}
}

// OptionalAuth returns middleware that validates JWT tokens if present,
// but allows unauthenticated requests to proceed.
func OptionalAuth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				next.ServeHTTP(w, r)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				next.ServeHTTP(w, r)
				return
			}

			claims := &Claims{}
			token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(jwtSecret), nil
			})

			if err == nil && token.Valid {
				ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
				ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
				ctx = context.WithValue(ctx, IsAdminKey, claims.IsAdmin)
				ctx = context.WithValue(ctx, WorkspaceGroupsKey, claims.WorkspaceGroups)
				r = r.WithContext(ctx)
			}

			next.ServeHTTP(w, r)
		})
	}
}
