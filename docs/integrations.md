# External Integrations

Guide to integrating with Google Workspace and GitHub. Includes design documentation for future Rippling HRIS integration.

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

## Rippling HRIS

### ⚠️ PLANNED - NOT YET IMPLEMENTED

This section contains design documentation for the future Rippling HRIS integration. The configuration variables are defined in the codebase but are not currently used.

**Status**: Design phase only. No client implementation exists.

### Planned Setup

1. Get API key from Rippling admin panel
2. Note your company ID
3. Configure custom field for `github_username`

### Planned Implementation

See `docs/FULL_REFERENCE.md` lines 451-600 for design documentation.

**Future file:** `internal/integrations/rippling/client.go`

```go
// PLANNED - Not yet implemented
type RipplingClient struct {
    APIKey     string
    CompanyID  string
    BaseURL    string
    HTTPClient *http.Client
}

func (r *RipplingClient) GetEmployees() ([]Employee, error) {
    // Fetch all employees from Rippling API
    // Returns: ID, email, name, job title, department, manager,
    //          employment status, start date, custom fields
}
```

### Planned Sync Service

**Note**: The `SyncService` described below is not implemented. The codebase includes `WorkspaceSyncService` as an alternative implementation for Google Workspace integration.

**Future file:** `internal/services/sync_service.go`

```go
// PLANNED - Not yet implemented
func (s *SyncService) SyncRipplingData() error {
    employees, _ := s.ripplingClient.GetEmployees()

    for _, emp := range employees {
        // Check if terminated
        if existingUser.IsActive && emp.Status == "terminated" {
            s.deactivationService.DeactivateUser(existingUser.ID)
        }

        // Upsert user with all data including github_username
        s.userRepo.Upsert(&models.User{
            Email:            emp.Email,
            RipplingID:       emp.ID,
            GitHubUsername:   emp.CustomFields["github_username"],
            // ... other fields
        })
    }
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
GITHUB_ORG=your-org-name

# Rippling (Defined but not yet used - planned feature)
RIPPLING_API_KEY=rpl_xxx
RIPPLING_COMPANY_ID=company_xxx
```

## Testing Integrations

### Mock Clients

Create mock implementations for testing:

```go
// internal/integrations/rippling/mock.go
type MockRipplingClient struct {
    Employees []Employee
}

func (m *MockRipplingClient) GetEmployees() ([]Employee, error) {
    return m.Employees, nil
}
```

### Integration Tests

```go
func TestRipplingSync(t *testing.T) {
    mockClient := &MockRipplingClient{
        Employees: []Employee{{
            Email: "test@example.com",
            Status: "active",
        }},
    }
    
    syncService := NewSyncService(userRepo, mockClient)
    err := syncService.SyncRipplingData()
    
    assert.NoError(t, err)
}
```

## Error Handling

Always wrap external API calls in error handling:

```go
func (s *SyncService) SyncRipplingData() error {
    employees, err := s.ripplingClient.GetEmployees()
    if err != nil {
        log.Printf("Rippling sync failed: %v", err)
        return fmt.Errorf("failed to fetch employees: %w", err)
    }
    
    // Continue processing...
}
```

## Rate Limiting

Respect API rate limits:

```go
type RateLimitedClient struct {
    limiter *rate.Limiter
}

func (c *RateLimitedClient) makeRequest() error {
    c.limiter.Wait(context.Background())
    // Make actual request
}
```

## Reference

For complete implementation details, see:
- Google OAuth: `docs/FULL_REFERENCE.md` lines 346-450
- GitHub: `docs/FULL_REFERENCE.md` lines 1800-1950
- Rippling (planned): `docs/FULL_REFERENCE.md` lines 451-600
