package handlers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	oauthConfig                     *oauth2.Config
	userRepo                        repositories.UserRepository
	roleRepo                        repositories.RoleRepository
	refreshTokenRepo                repositories.RefreshTokenRepository
	workspacePermissionSyncService  WorkspacePermissionSyncService
	workspaceAuthService            WorkspaceAuthorizationService
	jwtSecret                       string
	jwtExpiry                       time.Duration
	refreshExpiry                   time.Duration
	frontendURL                     string
	isProduction                    bool
}

// WorkspacePermissionSyncService interface to avoid import cycle
type WorkspacePermissionSyncService interface {
	SyncUserPermissions(ctx context.Context, userID, userEmail string) error
}

// WorkspaceAuthorizationService interface to avoid import cycle
type WorkspaceAuthorizationService interface {
	GetUserWorkspaceGroups(ctx context.Context, userID string) ([]string, error)
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(
	clientID, clientSecret, redirectURL string,
	userRepo repositories.UserRepository,
	roleRepo repositories.RoleRepository,
	refreshTokenRepo repositories.RefreshTokenRepository,
	jwtSecret string,
	jwtExpiry time.Duration,
	refreshExpiry time.Duration,
	frontendURL string,
	isProduction bool,
	workspacePermissionSyncService WorkspacePermissionSyncService,
	workspaceAuthService WorkspaceAuthorizationService,
) *AuthHandler {
	return &AuthHandler{
		oauthConfig: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		},
		userRepo:                       userRepo,
		roleRepo:                       roleRepo,
		refreshTokenRepo:               refreshTokenRepo,
		workspacePermissionSyncService: workspacePermissionSyncService,
		workspaceAuthService:           workspaceAuthService,
		jwtSecret:                      jwtSecret,
		jwtExpiry:                      jwtExpiry,
		refreshExpiry:                  refreshExpiry,
		frontendURL:                    frontendURL,
		isProduction:                   isProduction,
	}
}

// Login redirects to Google OAuth consent screen.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	state := generateState()
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		MaxAge:   300,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})

	url := h.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// Callback handles the OAuth callback from Google.
func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	// Verify state
	stateCookie, err := r.Cookie("oauth_state")
	if err != nil || stateCookie.Value != r.URL.Query().Get("state") {
		http.Error(w, "invalid state parameter", http.StatusBadRequest)
		return
	}

	// Clear the state cookie
	http.SetCookie(w, &http.Cookie{
		Name:   "oauth_state",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing authorization code", http.StatusBadRequest)
		return
	}

	// Exchange code for token
	token, err := h.oauthConfig.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, "failed to exchange token", http.StatusInternalServerError)
		return
	}

	// Get user info from Google
	client := h.oauthConfig.Client(r.Context(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, "failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var googleUser struct {
		ID        string `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"given_name"`
		LastName  string `json:"family_name"`
		Picture   string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
		http.Error(w, "failed to decode user info", http.StatusInternalServerError)
		return
	}

	// Find or create user
	user, err := h.userRepo.GetByEmail(r.Context(), googleUser.Email)
	if err != nil {
		// Create new user
		user = &models.User{
			ID:        uuid.New().String(),
			Email:     googleUser.Email,
			GoogleID:  googleUser.ID,
			FirstName: googleUser.FirstName,
			LastName:  googleUser.LastName,
			IsActive:  true,
		}
		if err := h.userRepo.Create(r.Context(), user); err != nil {
			http.Error(w, "failed to create user", http.StatusInternalServerError)
			return
		}

		// Auto-assign "Gatekeeper User" role to new users
		if gatekeeperUserRole, roleErr := h.roleRepo.GetByName(r.Context(), "Gatekeeper User"); roleErr == nil {
			_ = h.roleRepo.AssignToUserBySystem(r.Context(), user.ID, gatekeeperUserRole.ID)
		}
	}

	if !user.IsActive {
		http.Error(w, "account is deactivated", http.StatusForbidden)
		return
	}

	// Generate JWT (short-lived)
	jwtToken, err := h.generateJWT(user)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	// Set JWT as HttpOnly cookie (short-lived, 15m)
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    jwtToken,
		Path:     "/",
		MaxAge:   int(h.jwtExpiry.Seconds()),
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})

	// Generate and store refresh token (long-lived, 7d)
	refreshTokenValue, err := h.issueRefreshToken(r, user.ID)
	if err != nil {
		http.Error(w, "failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshTokenValue,
		Path:     "/api/v1/auth",
		MaxAge:   int(h.refreshExpiry.Seconds()),
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, h.frontendURL+"/login", http.StatusTemporaryRedirect)
}

// TestLogin allows authentication with any seeded user for development/testing.
// This bypasses Google OAuth and should only be used in non-production environments.
func (h *AuthHandler) TestLogin(w http.ResponseWriter, r *http.Request) {
	if h.isProduction {
		http.Error(w, "test login not available in production", http.StatusForbidden)
		return
	}

	var req struct {
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, "email is required", http.StatusBadRequest)
		return
	}

	// Find the user by email
	user, err := h.userRepo.GetByEmail(r.Context(), req.Email)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	if !user.IsActive {
		http.Error(w, "account is deactivated", http.StatusForbidden)
		return
	}

	// Generate JWT (short-lived)
	jwtToken, err := h.generateJWT(user)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	// Set JWT as HttpOnly cookie (short-lived, 15m)
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    jwtToken,
		Path:     "/",
		MaxAge:   int(h.jwtExpiry.Seconds()),
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})

	// Generate and store refresh token (long-lived, 7d)
	refreshTokenValue, err := h.issueRefreshToken(r, user.ID)
	if err != nil {
		http.Error(w, "failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshTokenValue,
		Path:     "/api/v1/auth",
		MaxAge:   int(h.refreshExpiry.Seconds()),
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})

	// Return user info
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user": map[string]interface{}{
			"id":         user.ID,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
			"is_admin":   user.IsAdmin,
		},
		"message": "Test login successful",
	})
}

// Logout clears the auth cookie and revokes refresh tokens.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Revoke all refresh tokens for this user
	if userID, ok := middleware.GetUserID(r.Context()); ok {
		_ = h.refreshTokenRepo.RevokeByUserID(r.Context(), userID)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

// Refresh validates the refresh token cookie, rotates it, and issues a new JWT.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil || cookie.Value == "" {
		http.Error(w, "missing refresh token", http.StatusUnauthorized)
		return
	}

	tokenHash := hashToken(cookie.Value)
	storedToken, err := h.refreshTokenRepo.GetByTokenHash(r.Context(), tokenHash)
	if err != nil {
		http.Error(w, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	if storedToken.Revoked || storedToken.ExpiresAt.Before(time.Now()) {
		http.Error(w, "refresh token expired or revoked", http.StatusUnauthorized)
		return
	}

	// Revoke old token (rotation)
	_ = h.refreshTokenRepo.RevokeByUserID(r.Context(), storedToken.UserID)

	// Look up user
	user, err := h.userRepo.GetByID(r.Context(), storedToken.UserID)
	if err != nil || !user.IsActive {
		http.Error(w, "user not found or deactivated", http.StatusUnauthorized)
		return
	}

	// Issue new JWT
	jwtToken, err := h.generateJWT(user)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    jwtToken,
		Path:     "/",
		MaxAge:   int(h.jwtExpiry.Seconds()),
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})

	// Issue new refresh token
	refreshTokenValue, err := h.issueRefreshToken(r, user.ID)
	if err != nil {
		http.Error(w, "failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshTokenValue,
		Path:     "/api/v1/auth",
		MaxAge:   int(h.refreshExpiry.Seconds()),
		HttpOnly: true,
		Secure:   h.isProduction,
		SameSite: http.SameSiteLaxMode,
	})

	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) issueRefreshToken(r *http.Request, userID string) (string, error) {
	rawToken := generateRandomToken()
	tokenHash := hashToken(rawToken)

	rt := &models.RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(h.refreshExpiry),
	}
	if err := h.refreshTokenRepo.Create(r.Context(), rt); err != nil {
		return "", err
	}
	return rawToken, nil
}

func (h *AuthHandler) generateJWT(user *models.User) (string, error) {
	ctx := context.Background()

	// Sync user permissions with workspace groups if service is available
	if h.workspacePermissionSyncService != nil {
		if err := h.workspacePermissionSyncService.SyncUserPermissions(ctx, user.ID, user.Email); err != nil {
			// Log error but don't fail login - fail open for user experience
			log.Printf("Warning: failed to sync workspace permissions for user %s: %v", user.Email, err)
		}

		// Re-read the user to pick up any IsAdmin flag changes from the sync
		if refreshedUser, err := h.userRepo.GetByID(ctx, user.ID); err == nil {
			user = refreshedUser
		}
	}

	// Get workspace groups for the user (empty slice if workspace service not available)
	var workspaceGroups []string
	if h.workspaceAuthService != nil {
		groups, err := h.workspaceAuthService.GetUserWorkspaceGroups(ctx, user.ID)
		if err != nil {
			// Log error but don't fail - use empty groups
			log.Printf("Warning: failed to get workspace groups for user %s: %v", user.Email, err)
		} else {
			workspaceGroups = groups
		}
	}

	claims := &middleware.Claims{
		UserID:          user.ID,
		Email:           user.Email,
		IsAdmin:         user.IsAdmin,
		WorkspaceGroups: workspaceGroups, // Include workspace groups in JWT
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(h.jwtExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(h.jwtSecret))
}

func generateState() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func generateRandomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
