# External Integrations

Guide to integrating with Google Workspace and GitHub.

## Google Workspace OAuth

### Setup

1. Create OAuth credentials in [Google Cloud Console](https://console.cloud.google.com)
2. Add authorized redirect URI: `http://localhost:8080/api/v1/auth/google/callback`
3. Set scopes:
   - `https://www.googleapis.com/auth/userinfo.email`
   - `https://www.googleapis.com/auth/userinfo.profile`
   - `https://www.googleapis.com/auth/admin.directory.user.readonly`

### Implementation

See `docs/FULL_REFERENCE.md` lines 346-450 for complete Google OAuth implementation.

**Key file:** `internal/handlers/auth.go`

```go
func HandleGoogleLogin(w http.ResponseWriter, r *http.Request) {
    url := googleOAuthConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
    http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func HandleGoogleCallback(w http.ResponseWriter, r *http.Request) {
    // Exchange code for token
    // Get user info from Google
    // Sync user to database
    // Generate JWT token
    // Return to frontend
}
```

## GitHub API

### Setup

1. Create Personal Access Token or GitHub App
2. Required scopes:
   - `admin:org` - Manage organization
   - `repo` - Access repositories
3. Store token securely

### Implementation

See `docs/FULL_REFERENCE.md` lines 1800-1950 for complete GitHub integration.

**Key file:** `internal/integrations/github/client.go`

```go
type Client struct {
    client *github.Client
    org    string
}

// Key methods (see client.go for full implementation)
func (c *Client) RemoveOrgMember(ctx context.Context, org, username string) error
func (c *Client) RemoveTeamMember(ctx context.Context, org, teamSlug, username string) error
func (c *Client) AddTeamMember(ctx context.Context, org, teamSlug, username string, role string) error
func (c *Client) GetTeamMembership(ctx context.Context, org, teamSlug, username string) (*github.Membership, error)
func (c *Client) ListTeams(ctx context.Context, org string) ([]*github.Team, error)
func (c *Client) ListTeamMembers(ctx context.Context, org, teamSlug string) ([]*github.User, error)
func (c *Client) SyncTeamMembership(ctx context.Context, org, username string, desiredTeams []string) error
```

### Deactivation Service

**Key file:** `internal/services/deactivation_service.go`

```go
func (s *DeactivationService) DeactivateUser(ctx context.Context, userID uuid.UUID) error {
    user, _ := s.userRepo.FindByID(userID)
    
    // Revoke GitHub access if username exists
    if user.GitHubUsername != nil {
        s.revokeGitHubAccess(ctx, *user.GitHubUsername)
    }
    
    // Revoke all system roles
    s.userRepo.RevokeAllRoles(userID)
    
    // Mark inactive
    user.IsActive = false
    s.userRepo.Update(user)
    
    // Audit log
    s.auditService.Log(...)
}
```

## Environment Variables

```bash
# Google (Implemented)
GOOGLE_CLIENT_ID=xxx.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=xxx
GOOGLE_REDIRECT_URL=http://localhost:8080/api/v1/auth/google/callback

# GitHub (Implemented)
GITHUB_TOKEN=ghp_xxx
GITHUB_ORG=your-org-name   # also the seeded GitHub app's external_id; unset → "example-org"

```

The Google Workspace integration is optional. When `GOOGLE_SERVICE_ACCOUNT_FILE`,
`GOOGLE_ADMIN_EMAIL` or `GOOGLE_DOMAIN` is unset, the server starts normally, logs
that it is skipping the initial Workspace sync, and manual sync requests
(`POST /api/v1/workspace/sync`) answer `400` with "Google Workspace integration is
not configured".

## Testing Integrations

### Mock Clients

Create mock implementations for testing:

```go
// internal/integrations/google/workspace_mock.go
type MockWorkspaceClient struct {
    Users []*admin.User
}

func (m *MockWorkspaceClient) ListUsers() ([]*admin.User, error) {
    return m.Users, nil
}
```

## Reference

For complete implementation details, see:
- Google OAuth: `docs/FULL_REFERENCE.md` lines 346-450
- GitHub: `docs/FULL_REFERENCE.md` lines 1800-1950
