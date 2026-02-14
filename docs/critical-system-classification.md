# Critical System Classification

Design specification for classifying applications by criticality and enforcing mandatory expiration dates for all access requests.

## Overview

All applications in Gatekeeper are assigned a criticality level that determines:
- Maximum allowed access duration
- Default expiration when requesting access
- Recommended expiration options presented to users

**Key Principle:** All access requests require an expiration date. For permanent access, applications must be assigned as base applications for a job role or department.

### Risk Matrix Examples
```
External + PII + Mission-Critical      → Critical (12h)
External + Source Code + Important     → Critical (24h)
Internal + Infrastructure + Important  → Sensitive (1wk)
Internal + Public + Nice-to-Have       → Standard (3wk)
```

### Features
- **Real-time Preview**: UI shows calculated risk level as you select options
- **Automatic Duration**: Maximum access durations calculated from risk factors
- **Regulatory Compliance**: External regulatory data (PII/PHI/Financial) has minimum 12h windows
- **Business Impact Modifiers**: Mission-critical apps get elevated risk + shorter access

## Classification Tiers

| Tier | Max Duration | Default | Recommended Options |
|------|--------------|---------|---------------------|
| **Critical** | 24 hours | 8 hours | 4 hours, 8 hours, 24 hours |
| **Sensitive** | 7 days | 3 days | 1 day, 3 days, 7 days |
| **Standard** | 14 days | 7 days | 3 days, 7 days, 14 days |

### Tier Definitions

**Critical** - Production systems, financial data, customer PII, security infrastructure
- Examples: AWS Production, Database Admin, Payment Processing, Secrets Manager
- Requires immediate revocation capability
- Access logged with enhanced detail

**Sensitive** - Internal tools with elevated privileges, development infrastructure
- Examples: Staging environments, CI/CD pipelines, Internal Analytics, Code Repositories (write)
- Standard approval workflow
- Weekly access review recommended

**Standard** - General business applications, read-only access
- Examples: Documentation wikis, Communication tools, Read-only dashboards
- May support auto-approval rules
- Bi-weekly access review acceptable

### Three-Factor Criticality Classification

**Factor 1: Data Sensitivity**
- PII (Personal Data), PHI (Health Data), Financial/Payment Data
- Credentials/Secrets, Source Code/IP, Internal Business Data
- Infrastructure Config, Public Data, No Sensitive Data

**Factor 2: Tool Type**
- **Internal**: Hosted/controlled by organization
- **External**: Third-party SaaS services

**Factor 3: Business Criticality**
- **Mission Critical**: Operations depend on it (-50% access duration)
- **Important**: Standard operational impact (baseline duration)
- **Nice to Have**: Low impact if unavailable (+50% access duration)

## Data Model Changes

### Applications Table Updates

Add three new columns to the `applications` table:

```sql
ALTER TABLE applications ADD COLUMN criticality_level VARCHAR(20) DEFAULT 'standard';
ALTER TABLE applications ADD COLUMN max_access_duration_hours INTEGER DEFAULT 336;
ALTER TABLE applications ADD COLUMN default_access_duration_hours INTEGER DEFAULT 168;

-- Add check constraint for valid criticality levels
ALTER TABLE applications ADD CONSTRAINT chk_criticality_level
    CHECK (criticality_level IN ('standard', 'sensitive', 'critical'));
```

**Field Definitions:**

| Field | Type | Description |
|-------|------|-------------|
| `criticality_level` | ENUM | One of: `standard`, `sensitive`, `critical` |
| `max_access_duration_hours` | INTEGER | Maximum allowed duration (24, 168, or 336) |
| `default_access_duration_hours` | INTEGER | Default when user doesn't specify (8, 72, or 168) |

**Duration Mappings:**

| Criticality | max_access_duration_hours | default_access_duration_hours |
|-------------|---------------------------|-------------------------------|
| critical | 24 | 8 |
| sensitive | 168 (7 days) | 72 (3 days) |
| standard | 336 (14 days) | 168 (7 days) |

### GORM Model Update

```go
type Application struct {
    ID                          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    Name                        string     `gorm:"size:255;not null"`
    Description                 string     `gorm:"type:text"`
    AppType                     string     `gorm:"size:50"`
    ExternalID                  string     `gorm:"size:255"`
    OwnerID                     *uuid.UUID `gorm:"type:uuid"`
    RequiresApproval            bool       `gorm:"default:true"`
    AutoApprovalRules           JSONMap    `gorm:"type:jsonb"`
    CriticalityLevel            string     `gorm:"size:20;default:'standard'"`
    MaxAccessDurationHours      int        `gorm:"default:336"`
    DefaultAccessDurationHours  int        `gorm:"default:168"`
    CreatedAt                   time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
    UpdatedAt                   time.Time  `gorm:"default:CURRENT_TIMESTAMP"`

    Owner *User `gorm:"foreignKey:OwnerID"`
}
```

### Base Application Assignments Table

New table for assigning applications as "base" for job roles/departments:

```sql
CREATE TABLE base_application_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID REFERENCES applications(id) ON DELETE CASCADE NOT NULL,
    assignment_type VARCHAR(20) NOT NULL, -- 'job_title', 'department'
    assignment_value VARCHAR(255) NOT NULL, -- e.g., 'Engineering', 'Senior Engineer'
    access_level VARCHAR(50) DEFAULT 'read', -- 'read', 'write', 'admin'
    assigned_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(application_id, assignment_type, assignment_value)
);

CREATE INDEX idx_base_assignments_type ON base_application_assignments(assignment_type, assignment_value);
```

**GORM Model:**

```go
type BaseApplicationAssignment struct {
    ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    ApplicationID   uuid.UUID  `gorm:"type:uuid;not null"`
    AssignmentType  string     `gorm:"size:20;not null"` // 'job_title' or 'department'
    AssignmentValue string     `gorm:"size:255;not null"`
    AccessLevel     string     `gorm:"size:50;default:'read'"`
    AssignedBy      *uuid.UUID `gorm:"type:uuid"`
    CreatedAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
    UpdatedAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP"`

    Application *Application `gorm:"foreignKey:ApplicationID"`
    Assigner    *User        `gorm:"foreignKey:AssignedBy"`
}
```

## Validation Rules

### Access Request Validation

All access requests MUST include an expiration date. The backend enforces:

1. **Required Expiration**: `expires_at` field is mandatory (not nullable)
2. **Maximum Duration**: `expires_at` must not exceed `application.max_access_duration_hours` from request time
3. **Default Application**: If `expires_at` not provided in request, default to `application.default_access_duration_hours`
4. **Minimum Duration**: `expires_at` must be at least 1 hour in the future

### Validation Logic

```go
func ValidateAccessRequestExpiration(req *AccessRequest, app *Application) error {
    now := time.Now()
    maxExpiry := now.Add(time.Duration(app.MaxAccessDurationHours) * time.Hour)
    minExpiry := now.Add(1 * time.Hour)

    // Apply default if not specified
    if req.ExpiresAt.IsZero() {
        req.ExpiresAt = now.Add(time.Duration(app.DefaultAccessDurationHours) * time.Hour)
    }

    // Validate minimum
    if req.ExpiresAt.Before(minExpiry) {
        return errors.New("expiration must be at least 1 hour from now")
    }

    // Validate maximum
    if req.ExpiresAt.After(maxExpiry) {
        return fmt.Errorf("expiration cannot exceed %d hours for %s applications",
            app.MaxAccessDurationHours, app.CriticalityLevel)
    }

    return nil
}
```

### Error Responses

```json
{
  "error": "validation_error",
  "message": "expiration cannot exceed 24 hours for critical applications",
  "details": {
    "field": "expires_at",
    "max_duration_hours": 24,
    "criticality_level": "critical"
  }
}
```

## Recommended Expiration Options

The UI presents recommended expiration options based on application criticality:

### Options Configuration

```go
var ExpirationOptions = map[string][]int{
    "critical":  {4, 8, 24},      // hours
    "sensitive": {24, 72, 168},   // hours (1d, 3d, 7d)
    "standard":  {72, 168, 336},  // hours (3d, 7d, 14d)
}
```

### API Response Format

`GET /api/v1/applications/{id}` includes expiration metadata:

```json
{
  "id": "uuid",
  "name": "Production Database",
  "criticality_level": "critical",
  "max_access_duration_hours": 24,
  "default_access_duration_hours": 8,
  "expiration_options": [
    {"hours": 4, "label": "4 hours"},
    {"hours": 8, "label": "8 hours", "is_default": true},
    {"hours": 24, "label": "24 hours (maximum)"}
  ]
}
```

### Custom Expiration

Users may enter a custom expiration within the maximum limit:
- UI allows free-form entry or date picker
- Backend validates against `max_access_duration_hours`
- Custom values stored exactly as specified

## Base Application Assignments

Base application assignments provide permanent access tied to job role or department, bypassing the expiration requirement.

### How It Works

1. Admin assigns an application as "base" for a job title or department
2. During Rippling sync, users matching the criteria receive automatic access
3. Access is permanent (no `expires_at`) until:
   - User's job title/department changes
   - Admin removes the base assignment
   - User is terminated

### Admin Assignment Flow

**Create Base Assignment:**

```
POST /api/v1/admin/base-assignments
```

```json
{
  "application_id": "uuid",
  "assignment_type": "department",
  "assignment_value": "Engineering",
  "access_level": "write"
}
```

**Response:**

```json
{
  "id": "uuid",
  "application": {
    "id": "uuid",
    "name": "GitHub"
  },
  "assignment_type": "department",
  "assignment_value": "Engineering",
  "access_level": "write",
  "affected_users_count": 45
}
```

### Rippling Sync Integration

When Rippling sync runs:

1. For each user, query base assignments matching their `job_title` and `department`
2. Compare with current `user_roles` where `expires_at IS NULL`
3. Grant missing base access (no expiration)
4. Revoke access where user no longer matches assignment criteria

```go
func SyncBaseApplicationAccess(user *User) error {
    // Find matching base assignments
    var assignments []BaseApplicationAssignment
    db.Where("(assignment_type = 'job_title' AND assignment_value = ?) OR "+
        "(assignment_type = 'department' AND assignment_value = ?)",
        user.JobTitle, user.Department).Find(&assignments)

    // Grant access for each assignment (permanent, no expiration)
    for _, assignment := range assignments {
        grantBaseAccess(user, assignment.ApplicationID, assignment.AccessLevel)
    }

    // Revoke base access user no longer qualifies for
    revokeStaleBaseAccess(user, assignments)

    return nil
}
```

### Identifying Base Access

To distinguish base access from requested access:

```sql
-- User roles with source tracking
ALTER TABLE user_roles ADD COLUMN access_source VARCHAR(20) DEFAULT 'request';
-- Values: 'request', 'base_assignment', 'admin_grant'

ALTER TABLE user_roles ADD COLUMN base_assignment_id UUID REFERENCES base_application_assignments(id);
```

## UI Behavior

### Application Creation/Edit Form

When admin creates or edits an application:

1. **Criticality Dropdown** with options: Standard, Sensitive, Critical
2. **Auto-populated durations** based on selection:
   - Selecting "Critical" sets max=24h, default=8h
   - Selecting "Sensitive" sets max=168h, default=72h
   - Selecting "Standard" sets max=336h, default=168h
3. **Override option** (collapsed by default) allows custom max/default within tier limits

```typescript
// Frontend constants
const CRITICALITY_DEFAULTS = {
  critical: { max: 24, default: 8, options: [4, 8, 24] },
  sensitive: { max: 168, default: 72, options: [24, 72, 168] },
  standard: { max: 336, default: 168, options: [72, 168, 336] },
};
```

### Access Request Form

When user requests access to an application:

1. **Display criticality badge** (Critical/Sensitive/Standard) with color coding
2. **Expiration selector** showing:
   - Radio buttons for recommended options (e.g., "4 hours", "8 hours", "24 hours")
   - Default option pre-selected
   - "Custom" option expanding to date/time picker
3. **Maximum duration notice** if user selects "Custom"
4. **Validation feedback** before submission

```typescript
// Example component structure
<ExpirationSelector
  criticality={application.criticality_level}
  options={application.expiration_options}
  maxHours={application.max_access_duration_hours}
  defaultHours={application.default_access_duration_hours}
  onChange={(expiresAt) => setExpiresAt(expiresAt)}
/>
```

### Visual Indicators

| Criticality | Badge Color | Icon |
|-------------|-------------|------|
| Critical | Red (#EF4444) | Shield with exclamation |
| Sensitive | Orange (#F59E0B) | Shield |
| Standard | Green (#10B981) | Check circle |

## Backend Enforcement

### POST /api/v1/access-requests Handler

```go
func CreateAccessRequest(w http.ResponseWriter, r *http.Request) {
    var req CreateAccessRequestInput
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "invalid request body")
        return
    }

    // Fetch application with criticality settings
    var app Application
    if err := db.First(&app, req.ApplicationID).Error; err != nil {
        respondError(w, http.StatusNotFound, "application not found")
        return
    }

    // Apply default expiration if not provided
    if req.ExpiresAt.IsZero() {
        req.ExpiresAt = time.Now().Add(
            time.Duration(app.DefaultAccessDurationHours) * time.Hour)
    }

    // Validate expiration against application limits
    if err := ValidateAccessRequestExpiration(&req, &app); err != nil {
        respondError(w, http.StatusBadRequest, err.Error())
        return
    }

    // Create access request
    accessRequest := AccessRequest{
        RequesterID:   currentUser.ID,
        ApplicationID: req.ApplicationID,
        Justification: req.Justification,
        ExpiresAt:     req.ExpiresAt,
        Status:        "pending",
    }

    if err := db.Create(&accessRequest).Error; err != nil {
        respondError(w, http.StatusInternalServerError, "failed to create request")
        return
    }

    // Audit log
    auditLog(currentUser.ID, "request_access", "access_request", accessRequest.ID, map[string]any{
        "application_id":     req.ApplicationID,
        "criticality_level":  app.CriticalityLevel,
        "requested_duration": time.Until(req.ExpiresAt).Hours(),
    })

    respondJSON(w, http.StatusCreated, accessRequest)
}
```

### Access Expiration Background Job

A background job runs periodically to expire access and trigger revocation:

```go
func ExpireAccessJob() {
    // Find all expired user_roles that are still active
    var expiredRoles []UserRole
    db.Where("expires_at < ? AND is_active = ?", time.Now(), true).Find(&expiredRoles)

    for _, role := range expiredRoles {
        // Mark as inactive
        role.IsActive = false
        db.Save(&role)

        // Get associated application for revocation
        var appRole ApplicationRole
        db.First(&appRole, role.RoleID)

        var app Application
        db.First(&app, appRole.ApplicationID)

        // Trigger Terraform revocation
        triggerTerraformRevocation(role.UserID, app)

        // Audit log
        auditLog(nil, "access_expired", "user_role", role.ID, map[string]any{
            "user_id":        role.UserID,
            "application_id": app.ID,
            "expired_at":     role.ExpiresAt,
        })

        // Notify user
        notifyAccessExpired(role.UserID, app)
    }
}
```

**Job Configuration:**

```go
// Run every 5 minutes
scheduler.Every(5).Minutes().Do(ExpireAccessJob)
```

### Terraform Revocation

When access expires, generate Terraform changes:

```go
func triggerTerraformRevocation(userID uuid.UUID, app Application) error {
    // Load user for external identifiers
    var user User
    db.First(&user, userID)

    switch app.AppType {
    case "github":
        return revokeGitHubAccess(user.GitHubUsername, app.ExternalID)
    case "okta":
        return revokeOktaAccess(user.Email, app.ExternalID)
    default:
        return generateTerraformPlan(user, app, "remove")
    }
}
```

## Migration Path

### Phase 1: Schema Update

1. Add new columns to `applications` table with defaults
2. Create `base_application_assignments` table
3. Add `access_source` and `base_assignment_id` to `user_roles`

### Phase 2: Data Migration

1. Classify existing applications (default to "standard")
2. Admin review and update criticality levels
3. Create base assignments for common role/department access patterns

### Phase 3: Enforcement

1. Deploy validation in access request handler
2. Enable expiration job
3. Update frontend to use new expiration UI

### Phase 4: Cleanup

1. Review existing access without expiration
2. Set expiration for non-base access
3. Notify users of upcoming expirations

## Summary

This design ensures:

- **All access has bounds** - Either time-limited or tied to job role
- **Criticality-appropriate limits** - Tighter controls for sensitive systems
- **User-friendly defaults** - Sensible presets reduce friction
- **Automated enforcement** - Background job handles revocation
- **Audit trail** - Complete logging of access lifecycle
- **Flexibility** - Base assignments support permanent role-based access
