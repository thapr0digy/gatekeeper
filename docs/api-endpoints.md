# API Endpoints

RESTful API reference for Gatekeeper access control platform.

## Base URL
```
http://localhost:8080/api/v1/
```

## Authentication
All API endpoints require JWT authentication via Google OAuth2.

**Header:**
```
Authorization: Bearer <jwt_token>
```

## Applications API

### List Applications
```http
GET /api/v1/applications
```

> **Note:** Applications with `app_type = "google_workspace"` are excluded from this endpoint. Workspace group access is managed automatically when users are granted access to applications via role-to-group mappings.

**Response:**
```json
{
  "data": [
    {
      "id": "uuid",
      "name": "GitHub Enterprise",
      "description": "Source code repository access",
      "app_type": "github",
      "external_id": "github-org-id",
      "owner_ids": ["user1-uuid", "user2-uuid"],
      "owners": [
        {
          "id": "user1-uuid",
          "email": "owner1@company.com",
          "first_name": "John",
          "last_name": "Doe"
        },
        {
          "id": "user2-uuid",
          "email": "owner2@company.com",
          "first_name": "Jane",
          "last_name": "Smith"
        }
      ],
      "requires_approval": true,
      "is_active": true,
      "data_sensitivity": "source_code",
      "tool_type": "external",
      "business_criticality": "important",
      "criticality_level": "critical",
      "max_access_duration_hours": 24,
      "default_access_duration_hours": 24,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

### Get Application
```http
GET /api/v1/applications/:id
```

**Response:** Single application object (same format as list item above)

### Create Application
```http
POST /api/v1/applications
```

**Request Body:**
```json
{
  "name": "Slack Workspace",
  "description": "Team communication platform",
  "app_type": "custom",
  "external_id": "slack-workspace-id",
  "owner_ids": ["user1-uuid", "user2-uuid"],
  "requires_approval": true,
  "data_sensitivity": "internal_business",
  "tool_type": "external",
  "business_criticality": "important"
}
```

**Response:** Created application object with calculated criticality fields

### Update Application
```http
PUT /api/v1/applications/:id
```

**Request Body:** Same as create (all fields optional for partial updates)

**Multiple Owners Update Example:**
```json
{
  "owner_ids": ["user1-uuid", "user2-uuid", "user3-uuid"]
}
```

**Response:** Updated application object

### Delete Application
```http
DELETE /api/v1/applications/:id
```

**Response:** `204 No Content`

## Users API

### List Users
```http
GET /api/v1/users
```

**Response:**
```json
{
  "data": [
    {
      "id": "uuid",
      "email": "john.doe@company.com",
      "google_id": "google-user-id",
      "rippling_id": "rippling-employee-id",
      "github_username": "johndoe",
      "first_name": "John",
      "last_name": "Doe",
      "department": "Engineering",
      "job_title": "Senior Developer",
      "manager_id": "manager-uuid",
      "employment_status": "active",
      "start_date": "2024-01-01",
      "is_active": true,
      "created_at": "2024-01-01T09:00:00Z",
      "updated_at": "2024-01-01T09:00:00Z"
    }
  ]
}
```

### Get Current User
```http
GET /api/v1/users/me
```

**Response:** Current authenticated user object

## Roles API

### List Roles
```http
GET /api/v1/roles
```

**Query Parameters:**
- `application_id` (optional) - Filter roles by application

**Response:**
```json
{
  "data": [
    {
      "id": "uuid",
      "application_id": "app-uuid",
      "name": "Developer",
      "description": "Read/write access to repositories",
      "terraform_resource": "github_team.developers",
      "permission": {"read": true, "write": true, "admin": false},
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

### Get Role
```http
GET /api/v1/roles/{id}
```

### Create Role
```http
POST /api/v1/roles
```

**Request Body:**
```json
{
  "application_id": "app-uuid",
  "name": "Admin",
  "description": "Full administrative access",
  "permission": "admin",
  "google_group_email": "app-admins@yourdomain.com"
}
```

- `google_group_email` (optional) — If provided, creates an `ApplicationGroupMapping` linking this role to the specified Google Workspace group.

### Update Role (Admin)
```http
PATCH /api/v1/roles/{id}
```

**Request Body (all fields optional):**
```json
{
  "name": "Updated Role Name",
  "description": "Updated description",
  "permission": "push",
  "is_active": true,
  "google_group_email": "new-group@yourdomain.com"
}
```

- `google_group_email` — Set to a group email to create/update the mapping. Set to `""` (empty string) to remove the mapping.
- **Revocation behavior**: If the role's group mapping changes and users have active access through the previous group, all active `user_roles` for this role are automatically revoked and an audit log entry is created.

### Get Role Group Mapping (Admin)
```http
GET /api/v1/roles/{id}/group-mapping
```

Returns the `ApplicationGroupMapping` for the specified role, or 404 if none exists.

### List Application Group Mappings (Admin)
```http
GET /api/v1/applications/{id}/group-mappings
```

**Response:**
```json
{
  "data": {
    "mappings": [
      {
        "id": "mapping-uuid",
        "application_id": "app-uuid",
        "role_id": "role-uuid",
        "google_group_email": "team@yourdomain.com",
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      }
    ]
  }
}
```

## Access Requests API

### List Access Requests
```http
GET /api/v1/access-requests
```

**Query Parameters:**
- `status` (optional) - Filter by status: `pending`, `approved`, `rejected`, `revoked`, `expired`
- `requester_id` (optional) - Filter by requester
- `role_id` (optional) - Filter by role

**Response:**
```json
{
  "data": [
    {
      "id": "uuid",
      "requester_id": "user-uuid",
      "role_id": "role-uuid",
      "status": "pending",
      "justification": "Need access to deploy new feature",
      "requested_at": "2024-01-15T10:30:00Z",
      "expires_at": "2024-01-16T10:30:00Z",

      "manager_status": "approved",
      "manager_reviewed_by": "manager-uuid",
      "manager_reviewed_at": "2024-01-15T11:00:00Z",
      "manager_notes": "Approved for feature deployment",

      "owner_status": "pending",
      "owner_reviewed_by": null,
      "owner_reviewed_at": null,
      "owner_notes": null,

      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T11:00:00Z"
    }
  ]
}
```

### Create Access Request
```http
POST /api/v1/access-requests
```

**Request Body:**
```json
{
  "role_id": "role-uuid",
  "justification": "Need temporary access to troubleshoot production issue",
  "expires_at": "2024-01-16T10:30:00Z"
}
```

### Approve/Reject Access Request
```http
POST /api/v1/access-requests/:id/review
```

**Request Body:**
```json
{
  "action": "approve",
  "notes": "Approved for emergency fix",
  "reviewer_type": "manager"
}
```

**Reviewer Types:**
- `manager` - Manager approval
- `owner` - Application owner approval

**Actions:**
- `approve` - Approve the request
- `reject` - Reject the request

## API Changes for Multiple Owners

### Key Changes
The API has been updated to support multiple system owners for applications:

**Request Format Changes:**
- `owner_id` (single string) → `owner_ids` (array of strings)
- All application create/update endpoints now accept owner arrays

**Response Format Changes:**
- Applications now include both `owner_ids` array and populated `owners` objects
- Backwards compatibility maintained for existing integrations

**Example Multiple Owners Request:**
```json
{
  "name": "Production Database",
  "owner_ids": ["dba1-uuid", "dba2-uuid", "manager-uuid"],
  "data_sensitivity": "pii",
  "business_criticality": "mission_critical"
}
```

**Example Multiple Owners Response:**
```json
{
  "id": "app-uuid",
  "name": "Production Database",
  "owner_ids": ["dba1-uuid", "dba2-uuid", "manager-uuid"],
  "owners": [
    {"id": "dba1-uuid", "email": "dba1@company.com", "first_name": "Alice", "last_name": "Admin"},
    {"id": "dba2-uuid", "email": "dba2@company.com", "first_name": "Bob", "last_name": "Admin"},
    {"id": "manager-uuid", "email": "mgr@company.com", "first_name": "Carol", "last_name": "Manager"}
  ],
  "criticality_level": "critical",
  "max_access_duration_hours": 12
}
```

## Error Responses

All endpoints return consistent error responses:

```json
{
  "error": "Validation failed",
  "message": "At least one owner is required",
  "code": "VALIDATION_ERROR"
}
```

**HTTP Status Codes:**
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Missing or invalid JWT token
- `403 Forbidden` - Insufficient permissions
- `404 Not Found` - Resource not found
- `422 Unprocessable Entity` - Validation errors
- `500 Internal Server Error` - Server errors

## Authentication Endpoints

### Google OAuth Login
```http
GET /api/v1/auth/google
```
Redirects to Google OAuth consent screen.

### OAuth Callback
```http
GET /api/v1/auth/callback
```
Handles Google OAuth callback and returns JWT tokens.

### Refresh Token
```http
POST /api/v1/auth/refresh
```

**Request Body:**
```json
{
  "refresh_token": "refresh-token-string"
}
```

**Response:**
```json
{
  "access_token": "new-jwt-token",
  "refresh_token": "new-refresh-token",
  "expires_in": 3600
}
```

### Logout
```http
POST /api/v1/auth/logout
```
Invalidates current refresh token.

## Workspace Integration API

The workspace integration API provides comprehensive Google Workspace synchronization capabilities including group management, organizational units, conflict resolution, rollback operations, and approval workflows.

### Workspace Group Management

#### List Groups
```http
GET /api/v1/workspace/groups
```
Lists all Google Workspace groups synchronized to Gatekeeper.

**Authentication:** Required

#### Get Group
```http
GET /api/v1/workspace/groups/:id
```
Retrieves detailed information about a specific workspace group.

**Authentication:** Required

#### Get Group Members
```http
GET /api/v1/workspace/groups/:id/members
```
Lists all members of a specific workspace group.

**Authentication:** Required

#### List Organizational Units
```http
GET /api/v1/workspace/org-units
```
Lists all organizational units from Google Workspace.

**Authentication:** Required

#### Get Organizational Unit
```http
GET /api/v1/workspace/org-units/:id
```
Retrieves detailed information about a specific organizational unit.

**Authentication:** Required

#### Get User Groups
```http
GET /api/v1/users/:id/groups
```
Lists all workspace groups that a specific user belongs to.

**Authentication:** Required

### Workspace Sync Operations

#### Create Manual Snapshot
```http
POST /api/v1/workspace/snapshot
```
Creates a manual snapshot of current workspace state before sync operations.

**Authentication:** Required (Admin only)

#### Trigger Sync
```http
POST /api/v1/workspace/sync
```
Triggers a manual synchronization between Google Workspace and Gatekeeper.

**Authentication:** Required (Admin only)

#### Get Sync Status
```http
GET /api/v1/workspace/sync/status
```
Retrieves the current status of workspace synchronization operations.

**Authentication:** Required (Admin only)

### Conflict Management

#### List Conflicts
```http
GET /api/v1/workspace/conflicts
```
Lists all detected conflicts between workspace and local data.

**Authentication:** Required (Admin only)

#### Get Conflict
```http
GET /api/v1/workspace/conflicts/:id
```
Retrieves detailed information about a specific conflict.

**Authentication:** Required (Admin only)

#### Get Pending Conflicts
```http
GET /api/v1/workspace/conflicts/pending
```
Lists all conflicts awaiting resolution.

**Authentication:** Required (Admin only)

#### Get Critical Conflicts
```http
GET /api/v1/workspace/conflicts/critical
```
Lists conflicts marked as critical priority requiring immediate attention.

**Authentication:** Required (Admin only)

#### Get Escalated Conflicts
```http
GET /api/v1/workspace/conflicts/escalated
```
Lists conflicts that have been escalated for manual review.

**Authentication:** Required (Admin only)

#### Detect Conflicts
```http
POST /api/v1/workspace/conflicts/detect
```
Triggers conflict detection across workspace data.

**Authentication:** Required (Admin only)

#### Resolve Conflicts
```http
POST /api/v1/workspace/conflicts/resolve
```
Resolves specified conflicts based on provided resolution strategy.

**Authentication:** Required (Admin only)

**Request Body:**
```json
{
  "conflict_ids": ["conflict-uuid-1", "conflict-uuid-2"],
  "resolution_strategy": "prefer_workspace",
  "notes": "Resolving conflicts after org restructure"
}
```

#### Escalate Conflict
```http
POST /api/v1/workspace/conflicts/:id/escalate
```
Escalates a conflict for manual administrative review.

**Authentication:** Required (Admin only)

#### Auto-Resolve Conflicts
```http
POST /api/v1/workspace/conflicts/auto-resolve
```
Processes automatic conflict resolution based on configured rules.

**Authentication:** Required (Admin only)

#### Retry Failed Conflicts
```http
POST /api/v1/workspace/conflicts/retry
```
Retries resolution of previously failed conflicts.

**Authentication:** Required (Admin only)

#### Get Conflict Analytics
```http
GET /api/v1/workspace/conflicts/analytics
```
Retrieves analytics and metrics about conflict patterns and resolution.

**Authentication:** Required (Admin only)

### Conflict Rule Management

#### List Conflict Rules
```http
GET /api/v1/workspace/conflicts/rules
```
Lists all configured conflict resolution rules.

**Authentication:** Required (Admin only)

#### Get Conflict Rule
```http
GET /api/v1/workspace/conflicts/rules/:id
```
Retrieves a specific conflict resolution rule.

**Authentication:** Required (Admin only)

#### Create Conflict Rule
```http
POST /api/v1/workspace/conflicts/rules
```
Creates a new conflict resolution rule.

**Authentication:** Required (Admin only)

**Request Body:**
```json
{
  "name": "Prefer Workspace for Groups",
  "conflict_type": "group_mismatch",
  "resolution_strategy": "prefer_workspace",
  "priority": 100,
  "is_active": true
}
```

#### Update Conflict Rule
```http
PUT /api/v1/workspace/conflicts/rules/:id
```
Updates an existing conflict resolution rule.

**Authentication:** Required (Admin only)

#### Delete Conflict Rule
```http
DELETE /api/v1/workspace/conflicts/rules/:id
```
Deletes a conflict resolution rule.

**Authentication:** Required (Admin only)

### Conflict Notifications

#### List Conflict Notifications
```http
GET /api/v1/workspace/conflicts/notifications
```
Lists conflict notifications for the current user.

**Authentication:** Required

#### Mark Notification as Read
```http
PUT /api/v1/workspace/conflicts/notifications/:id/read
```
Marks a conflict notification as read.

**Authentication:** Required

### Rollback Management

#### Create Snapshot
```http
POST /api/v1/workspace/rollback/snapshots
```
Creates a new rollback snapshot of current workspace state.

**Authentication:** Required (Admin only)

**Request Body:**
```json
{
  "description": "Pre-migration snapshot",
  "include_groups": true,
  "include_users": true,
  "include_org_units": true
}
```

#### List Snapshots
```http
GET /api/v1/workspace/rollback/snapshots
```
Lists all available rollback snapshots.

**Authentication:** Required (Admin only)

#### Get Snapshot
```http
GET /api/v1/workspace/rollback/snapshots/:id
```
Retrieves detailed information about a specific snapshot.

**Authentication:** Required (Admin only)

#### Initiate Rollback
```http
POST /api/v1/workspace/rollback/operations
```
Initiates a rollback operation to restore a previous snapshot.

**Authentication:** Required (Admin only)

**Request Body:**
```json
{
  "snapshot_id": "snapshot-uuid",
  "reason": "Reverting failed migration",
  "requires_approval": true
}
```

#### List Rollback Operations
```http
GET /api/v1/workspace/rollback/operations
```
Lists all rollback operations (past and pending).

**Authentication:** Required (Admin only)

#### Get Rollback Operation
```http
GET /api/v1/workspace/rollback/operations/:id
```
Retrieves detailed information about a specific rollback operation.

**Authentication:** Required (Admin only)

#### Approve Rollback
```http
POST /api/v1/workspace/rollback/operations/:id/approve
```
Approves a pending rollback operation.

**Authentication:** Required (Admin only)

**Request Body:**
```json
{
  "approver_notes": "Approved after verification"
}
```

#### Execute Rollback
```http
POST /api/v1/workspace/rollback/operations/:id/execute
```
Executes an approved rollback operation.

**Authentication:** Required (Admin only)

#### Cancel Rollback
```http
POST /api/v1/workspace/rollback/operations/:id/cancel
```
Cancels a pending or in-progress rollback operation.

**Authentication:** Required (Admin only)

**Request Body:**
```json
{
  "reason": "Issue resolved without rollback"
}
```

#### Get Active Rollbacks
```http
GET /api/v1/workspace/rollback/active
```
Lists all currently active rollback operations.

**Authentication:** Required (Admin only)

#### Get Pending Approvals
```http
GET /api/v1/workspace/rollback/pending-approvals
```
Lists all rollback operations awaiting approval.

**Authentication:** Required (Admin only)

#### Get Rollback Status
```http
GET /api/v1/workspace/rollback/status
```
Retrieves current rollback system status and health.

**Authentication:** Required (Admin only)

#### Get Rollback Metrics
```http
GET /api/v1/workspace/rollback/metrics
```
Retrieves rollback operation metrics and statistics.

**Authentication:** Required (Admin only)

#### Cleanup Expired Snapshots
```http
POST /api/v1/workspace/rollback/cleanup
```
Removes expired snapshots based on retention policy.

**Authentication:** Required (Admin only)

### Approval Workflows

#### Create Workflow
```http
POST /api/v1/approval-workflows
```
Creates a new approval workflow configuration.

**Authentication:** Required (Admin only)

**Request Body:**
```json
{
  "name": "High Risk Access Workflow",
  "description": "Requires VP approval for critical systems",
  "approval_type": "sequential",
  "required_approvers": ["vp-uuid"],
  "approval_groups": ["security-team-uuid"],
  "timeout_hours": 24,
  "is_active": true
}
```

#### List Workflows
```http
GET /api/v1/approval-workflows
```
Lists all approval workflows.

**Authentication:** Required

#### Get Workflow
```http
GET /api/v1/approval-workflows/:id
```
Retrieves a specific approval workflow.

**Authentication:** Required

#### Update Workflow
```http
PUT /api/v1/approval-workflows/:id
```
Updates an existing approval workflow.

**Authentication:** Required (Admin only)

#### Delete Workflow
```http
DELETE /api/v1/approval-workflows/:id
```
Deletes an approval workflow.

**Authentication:** Required (Admin only)

### Approval Processing

#### Process Approval
```http
POST /api/v1/approvals/:id/process
```
Processes an approval decision (approve or reject).

**Authentication:** Required

**Request Body:**
```json
{
  "decision": "approved",
  "notes": "Access granted for project work"
}
```

#### Get Pending Approvals
```http
GET /api/v1/approvals/pending
```
Lists all approvals pending for the current user.

**Authentication:** Required

#### Get Request Approvals
```http
GET /api/v1/access-requests/:id/approvals
```
Lists all approval steps for a specific access request.

**Authentication:** Required

### Delegation Management

#### Create Delegation
```http
POST /api/v1/approval-delegations
```
Creates an approval delegation when unavailable.

**Authentication:** Required

**Request Body:**
```json
{
  "delegate_to": "delegate-user-uuid",
  "start_date": "2024-02-01T00:00:00Z",
  "end_date": "2024-02-07T23:59:59Z",
  "reason": "Out of office for training"
}
```

#### List Delegations
```http
GET /api/v1/approval-delegations
```
Lists all approval delegations.

**Authentication:** Required

#### Get Delegation
```http
GET /api/v1/approval-delegations/:id
```
Retrieves a specific delegation.

**Authentication:** Required

#### Revoke Delegation
```http
POST /api/v1/approval-delegations/:id/revoke
```
Revokes an active delegation early.

**Authentication:** Required

**Request Body:**
```json
{
  "reason": "Returned early from leave"
}
```

#### Get My Delegations
```http
GET /api/v1/approval-delegations/me
```
Lists all delegations for the current user (both delegating and delegated to).

**Authentication:** Required

### Approval Analytics

#### Get Workflow Stats
```http
GET /api/v1/approval-workflows/stats
```
Retrieves statistics across all approval workflows.

**Authentication:** Required (Admin only)

#### Get Approval Stats
```http
GET /api/v1/approvals/stats
```
Retrieves statistics about approval processing (response times, approval rates).

**Authentication:** Required (Admin only)

#### Get Workflow Metrics
```http
GET /api/v1/approval-workflows/:id/metrics
```
Retrieves metrics for a specific approval workflow.

**Authentication:** Required (Admin only)

## Admin Migration API

The admin migration API is available only when workspace authentication is configured.

### Get Migration Status
```http
GET /api/v1/admin/migrate/status
```
Retrieves the status of admin permission migration from workspace groups.

**Authentication:** Required (Admin only)

### Dry Run Migration
```http
POST /api/v1/admin/migrate/dry-run
```
Performs a dry run of admin permission migration without making changes.

**Authentication:** Required (Admin only)

### Sync From Groups
```http
POST /api/v1/admin/migrate/sync-from-groups
```
Synchronizes admin permissions from Google Workspace groups to Gatekeeper.

**Authentication:** Required (Admin only)

## Admin Group Scripts API

### Get Group Scripts
```http
GET /api/v1/admin/group-scripts
```
Returns dynamically generated gcloud commands for managing Google Workspace access groups based on configured application group mappings.

**Authentication:** Required (Admin only)

**Response:**
```json
{
  "data": {
    "domain": "lindosecurity.com",
    "groups": [
      {
        "email": "github-dev-team@lindosecurity.com",
        "display_name": "Github Dev Team",
        "description": "GitHub - dev-team access",
        "app_name": "GitHub",
        "role_name": "dev-team"
      }
    ],
    "scripts": {
      "create": "#!/bin/bash\n# Create Google Workspace groups...",
      "verify": "#!/bin/bash\n# Verify Google Workspace groups...",
      "rollback": "#!/bin/bash\n# Emergency rollback..."
    }
  }
}
```

**Script types:**
- `create` - gcloud commands to create all mapped Google Workspace groups
- `verify` - gcloud commands to check that all required groups exist
- `rollback` - Emergency script to remove all members from access groups

## Integration Sync API

Integration sync endpoints manage Terraform and infrastructure provider synchronization. These routes replace the previous `/admin/terraform/*` endpoints.

### Trigger Sync
```http
POST /api/v1/admin/integrations/sync
```
Triggers a manual synchronization of all configured integration providers.

**Authentication:** Required (Admin only)

### Get Sync Status
```http
GET /api/v1/admin/integrations/sync/status
```
Retrieves the current status of integration synchronization operations.

**Authentication:** Required (Admin only)

### CI Webhook
```http
POST /api/v1/admin/integrations/sync/webhook
```
Receives webhook calls from CI pipelines (e.g., after `terraform apply`) to trigger an automatic sync. Authenticated via shared secret rather than JWT.

**Headers:**
```
X-Webhook-Secret: <shared-secret>
```

**Request Body:** Raw `terraform output -json` content:
```json
{
  "github_teams": {
    "value": {
      "backend-developers": {
        "id": "123456",
        "name": "backend-developers",
        "description": "Backend Development Team",
        "external_id": "123456",
        "terraform_key": "backend-developers"
      }
    }
  }
}
```

**Authentication:** Shared secret via `X-Webhook-Secret` header (configured by `TERRAFORM_WEBHOOK_SECRET` env var)

**Response:**
```json
{
  "status": "completed",
  "operation_id": "uuid",
  "duration": "2.5s",
  "resources_created": 1,
  "resources_updated": 0,
  "resources_deleted": 0,
  "roles_created": 1,
  "roles_updated": 0,
  "errors": []
}
```

### Get Integration Health Status
```http
GET /api/v1/admin/integrations/status
```
Returns per-provider health status aggregated from terraform resources and sync operations.

**Authentication:** Required (Admin only)

**Response:**
```json
{
  "integrations": [
    {
      "provider": "github",
      "label": "GitHub",
      "status": "in_sync",
      "resource_count": 3,
      "last_sync_at": "2026-03-01T12:00:00Z"
    },
    {
      "provider": "google_workspace",
      "label": "Google Workspace",
      "status": "in_sync",
      "resource_count": 5,
      "last_sync_at": "2026-03-01T11:45:00Z"
    }
  ],
  "last_operation": {
    "id": "uuid",
    "status": "completed",
    "started_at": "2026-03-01T12:00:00Z",
    "triggered_by": "webhook"
  },
  "worker_running": true
}
```

### List Resources
```http
GET /api/v1/admin/integrations/resources
```
Lists all tracked integration resources across providers.

**Authentication:** Required (Admin only)

**Query Parameters:**
- `provider` (optional) — Filter by provider (e.g., `github`, `gcp`)
- `resource_type` (optional) — Filter by resource type (e.g., `team`)

### List Operations
```http
GET /api/v1/admin/integrations/operations
```
Lists sync operations with pagination.

**Authentication:** Required (Admin only)

**Query Parameters:**
- `limit` (optional) — Number of results (default: 20)

### Get Operation
```http
GET /api/v1/admin/integrations/operations/{id}
```
Retrieves details for a specific sync operation.

**Authentication:** Required (Admin only)

## Revocation Monitoring API

Admin-only endpoints for monitoring the NATS JetStream revocation pipeline.

### Get Revocation Summary
```http
GET /api/v1/admin/revocations/summary
```
Returns aggregate revocation event counts and NATS pipeline health status.

**Authentication:** Required (Admin only)

**Response:**
```json
{
  "success": true,
  "data": {
    "total_queued": 142,
    "total_completed": 135,
    "total_failed": 4,
    "total_skipped": 38,
    "failed_last_24h": 2,
    "completed_last_24h": 8,
    "nats_connected": true
  }
}
```

### List Revocation Events
```http
GET /api/v1/admin/revocations/events
```
Returns paginated revocation events parsed from audit logs.

**Authentication:** Required (Admin only)

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `status` | string | Filter by status: `queued`, `completed`, `failed`, `skipped` |
| `user_email` | string | Filter by user email address |
| `start_date` | RFC3339 | Filter events from this date |
| `end_date` | RFC3339 | Filter events until this date |
| `page` | integer | Page number (default: 1) |
| `per_page` | integer | Items per page (default: 20, max: 100) |

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "action": "revocation.failed",
      "user_email": "john@example.com",
      "application_id": "app-uuid",
      "application_name": "Slack",
      "role_id": "role-uuid",
      "error": "Google API 503",
      "attempts": 3,
      "created_at": "2026-03-01T10:30:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 4,
    "total_pages": 1
  }
}
```

### Get Revocation Event
```http
GET /api/v1/admin/revocations/events/{id}
```
Returns a single revocation event with full metadata.

**Authentication:** Required (Admin only)

### Retry Revocation Event
```http
POST /api/v1/admin/revocations/events/{id}/retry
```
Re-publishes a failed revocation event to NATS for reprocessing. Only events with `revocation.failed` action can be retried.

**Authentication:** Required (Admin only)

**Responses:**
| Status | Description |
|--------|-------------|
| 200 | Event re-queued successfully (`{"status": "queued"}`) |
| 404 | Event not found |
| 409 | Event is not in failed state |
| 503 | NATS publisher not available |

### Resolve Revocation Event
```http
POST /api/v1/admin/revocations/events/{id}/resolve
```
Marks a failed revocation event as manually resolved. Creates a `revocation.resolved` audit log entry without re-publishing to NATS.

**Authentication:** Required (Admin only)

**Responses:**
| Status | Description |
|--------|-------------|
| 200 | Event resolved successfully (`{"status": "resolved"}`) |
| 404 | Event not found |
| 409 | Event is not in failed state |

## Drift Detection API

Admin-only endpoints for detecting and remediating GitHub team membership drift from Google Workspace groups.

### Get Drift Summary
```http
GET /api/v1/admin/drift/summary
```
Returns aggregate drift event counts and last scan timestamp.

**Authentication:** Required (Admin only)

**Response:**
```json
{
  "total_pending": 3,
  "total_removed": 12,
  "total_approved": 5,
  "total_ignored": 2,
  "pending_last_24h": 1,
  "last_scan_at": "2026-03-10T14:30:00Z"
}
```

### List Drift Events
```http
GET /api/v1/admin/drift/events
```
Returns paginated drift events with filtering.

**Authentication:** Required (Admin only)

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `status` | string | Filter by status: `pending`, `removed`, `approved`, `ignored` |
| `provider` | string | Filter by provider (default: `github`) |
| `drift_type` | string | Filter by drift type: `unauthorized_access`, `missing_access` |
| `start_date` | YYYY-MM-DD | Filter events detected from this date |
| `end_date` | YYYY-MM-DD | Filter events detected until this date |
| `page` | integer | Page number (default: 1) |
| `per_page` | integer | Items per page (default: 20, max: 100) |

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "provider": "github",
      "drift_type": "unauthorized_access",
      "external_user": "johndoe",
      "external_resource": "dev-team",
      "google_group_email": "github-dev-team@lindosecurity.com",
      "role_id": "role-uuid",
      "application_id": "app-uuid",
      "detected_at": "2026-03-10T14:30:00Z",
      "remediation_status": "pending",
      "created_at": "2026-03-10T14:30:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 3,
    "total_pages": 1
  }
}
```

### Remediate Drift Event
```http
POST /api/v1/admin/drift/{id}/remediate
```
Executes a remediation action on a pending drift event.

**Authentication:** Required (Admin only)

**Request Body:**
```json
{
  "action": "remove_from_github",
  "notes": "Optional notes"
}
```

**Actions:**
| Action | Effect |
|--------|--------|
| `remove_from_github` | Removes user from GitHub team via API |
| `add_to_google_group` | Marks as approved (manual Google group addition) |
| `ignore` | Marks as ignored (notes required) |

**Response:** Updated drift event object

### Trigger Drift Scan
```http
POST /api/v1/admin/drift/scan
```
Triggers a manual drift detection scan.

**Authentication:** Required (Admin only)

**Response:**
```json
{
  "mappings_scanned": 8,
  "drift_events_created": 2,
  "errors": 0,
  "duration": 1500000000
}
```

## Audit Logs API

### List Audit Logs
```http
GET /api/v1/audit-logs
```

Returns paginated audit log entries. Admins see all logs; regular users see only their own.

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `page` | integer | Page number (default: 1) |
| `per_page` | integer | Items per page (default: 50, max: 100) |
| `action` | string | Filter by action type (e.g., `access_request.create`) |
| `resource_type` | string | Filter by resource type (e.g., `application`) |
| `start_date` | RFC3339 | Filter logs from this date (inclusive) |
| `end_date` | RFC3339 | Filter logs until this date (inclusive) |
| `user_id` | UUID | Filter by user (admin-only; ignored for regular users) |

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "user_id": "user-uuid",
      "action": "access_request.create",
      "resource_type": "access_request",
      "resource_id": "request-uuid",
      "metadata": { "role_name": "dev-team", "application": "GitHub" },
      "ip_address": "192.168.1.1",
      "created_at": "2026-02-25T10:30:00Z",
      "user": { "id": "user-uuid", "email": "user@example.com" }
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 50,
    "total": 150,
    "total_pages": 3
  }
}
```

### Export Audit Logs (CSV)
```http
GET /api/v1/audit-logs/export
```

Returns all matching audit logs as a CSV file download. Same access control as the list endpoint.

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `action` | string | Filter by action type (e.g., `access_request.create`) |
| `resource_type` | string | Filter by resource type (e.g., `application`) |
| `start_date` | RFC3339 | Filter logs from this date (inclusive) |
| `end_date` | RFC3339 | Filter logs until this date (inclusive) |
| `user_id` | UUID | Filter by user (admin-only) |

**Response:** CSV file with headers: `Timestamp, User Email, Action, Resource Type, Resource ID, IP Address, Metadata`

**Headers:**
- `Content-Type: text/csv`
- `Content-Disposition: attachment; filename="audit-logs-YYYY-MM-DD.csv"`

Max 10,000 rows per export.