# Google Workspace Group-Based Access Control

## Overview

Gatekeeper manages application access through Google Workspace groups. Groups and their membership are managed by IT directly in Google Workspace. Terraform reads existing groups via data sources and exports their metadata. When a user's access request is approved, Gatekeeper logs a pending provisioning request for IT to fulfill. Access revocation and expiration set a `pending_remove` status.

Workspace groups are internal infrastructure — they are not visible to end users. The application list API and user roles API both exclude `google_workspace` app types, so workspace groups never appear in access request forms or the dashboard "My Access" view.

**Current pilot:** GitHub application on `lindosecurity.com`.

## Architecture

```
IT creates/manages groups in Google Workspace
        │
        ▼
Terraform reads groups (data sources)
        │
        ▼
Terraform sync imports groups → creates roles + ApplicationGroupMappings
        │
        ▼
Access Request Approved
        │
        ▼
AccessEventService.PublishGranted()
        │
        ├── Looks up ApplicationGroupMapping (role → Google group)
        ├── Gets user email from UserRepository
        ├── Calls logOnlyGroupService.AddUserToGroup() → audit log + pending status
        └── Sets provisioning_status = "pending_add" on UserRole
        │
        ▼
IT provisions membership in Google Workspace
        │
        ▼
Workspace sync confirms membership
```

### Components

| Component | File | Purpose |
|-----------|------|---------|
| `ApplicationGroupMapping` | `models/application_group_mapping.go` | Maps app roles to Google group emails |
| `ApplicationGroupMappingRepository` | `repositories/application_group_mapping_repository.go` | CRUD for group mappings |
| `AccessEventService` | `services/access_event_service.go` | Orchestrates grant/revoke/expire events |
| `logOnlyGroupService` | `services/access_event_service.go` | Logs provisioning requests (no terraform apply) |
| `TerraformSyncService` | `services/terraform_sync_service.go` | Syncs terraform outputs to DB, auto-creates group mappings |
| `GroupScriptsHandler` | `handlers/group_scripts.go` | Generates gcloud scripts for admins |
| `SeedService` | `services/seed_service.go` | Seeds GitHub group mappings on startup |

### Data Flow

1. **IT manages groups**: IT creates and maintains Google Workspace groups and membership directly
2. **Terraform reads groups**: GCP module uses `data "googleworkspace_group"` to read existing groups
3. **Sync phase**: `TerraformSyncService` reads terraform outputs and creates roles + `ApplicationGroupMappings` automatically
4. **Seed phase** (server startup): `SeedService` creates additional `application_group_mappings` entries for GitHub roles using the `github-<team>@<domain>` naming convention
5. **API filtering**: The `GET /api/v1/applications` endpoint excludes `google_workspace` apps, and `GetUserRoles` excludes roles linked to workspace apps. Users only see actual applications in access request forms and dashboard views.
6. **Request phase**: User submits access request for a role → dual approval workflow
7. **Grant phase**: On approval, `AccessEventService.PublishGranted()` resolves the mapping and logs a pending provisioning request (sets `provisioning_status = "pending_add"`)
8. **IT fulfills**: IT adds the user to the Google group in Google Workspace
9. **Confirm phase**: Workspace group sync detects the membership change
10. **Revoke/Expire phase**: `PublishRevoked()` or `PublishExpired()` sets `provisioning_status = "pending_remove"` and logs the request for IT

### Provisioning Status Flow

```
none → pending_add → provisioned (confirmed by workspace sync)
                   → pending_remove → none (after IT removes)
```

## Configuration

### Required Environment Variables

```bash
# Google Workspace domain for group email generation
GOOGLE_DOMAIN=lindosecurity.com

# Terraform working directory (resolved to absolute path on startup)
TERRAFORM_DIR=../terraform/environments/dev
```

### Group Naming Convention

Groups follow the pattern: `<application>-<role>@<domain>`

| Role | Google Group |
|------|-------------|
| `dev-team` | `github-dev-team@lindosecurity.com` |
| `infra-team` | `github-infra-team@lindosecurity.com` |
| `security-team` | `github-security-team@lindosecurity.com` |
| `qa-team` | `github-qa-team@lindosecurity.com` |
| `data-and-automation-team` | `github-data-team@lindosecurity.com` |
| `product-team` | `github-product-team@lindosecurity.com` |
| `support-team` | `github-support-team@lindosecurity.com` |

Note: `dev-interns-team` does not have a group mapping (no Google group).

## Setup Guide

### 1. Create Google Workspace Groups (IT Responsibility)

IT creates groups directly in Google Workspace Admin Console or via gcloud CLI. Admins can get the gcloud commands from the UI at `/admin/group-scripts`:

```bash
# Authenticate with gcloud
gcloud auth login

# Create groups (example for one group)
gcloud identity groups create "github-dev-team@lindosecurity.com" \
    --display-name="Github Dev Team" \
    --description="GitHub - dev-team access" \
    --labels="cloudidentity.googleapis.com/groups.discussion_forum"
```

The admin UI at `/admin/group-scripts` generates complete scripts for all configured mappings with copy-to-clipboard support.

### 2. Terraform Reads Groups

After IT creates the groups, Terraform data sources read them:

```hcl
# terraform/modules/gcp/main.tf
data "googleworkspace_group" "teams" {
  for_each = var.teams
  email    = "${each.key}@${var.domain}"
}
```

Run `terraform plan` to verify groups are readable. No resources are created or destroyed for GCP groups — they are read-only data sources.

### 3. Sync Imports Groups to Gatekeeper

The terraform sync worker reads `terraform output -json` and imports:
- `google_workspace_groups` → creates terraform resources, roles, and `ApplicationGroupMappings`
- `github_teams` → creates terraform resources and roles for GitHub teams

### 4. Verify Seed Data

On server startup, `SeedService` creates `application_group_mappings` for GitHub roles. Check server logs:

```
Seed: created group mapping github-dev-team@lindosecurity.com (id=...)
```

## Testing

### Manual Testing with testuser1@lindosecurity.com

1. **Start the server** and confirm seed logs show group mapping creation
2. **Log in as testuser1@lindosecurity.com**
3. **Create an access request** for a GitHub role (e.g. `dev-team`)
4. **Approve the request** as a manager and owner
5. **Verify** the audit log shows `group.provisioning_pending` with `operation: add`
6. **Check** the `user_roles` table for `provisioning_status = 'pending_add'`

### Verifying the Admin UI

1. **Log in as an admin user**
2. **Navigate to** `/admin/group-scripts` (visible in nav bar for admins only)
3. **Verify** the groups table shows all 7 GitHub team mappings
4. **Test copy buttons** for each script tab (Create, Verify, Rollback)

### API Testing

```bash
# Get group scripts (requires admin JWT)
curl -H "Authorization: Bearer <token>" \
  http://localhost:8080/api/v1/admin/group-scripts
```

## Emergency Rollback

The "Emergency Rollback" tab in the admin UI generates a script that removes all members from all access groups. This should only be used in emergency situations.

The script:
1. Lists all members of each group via `gcloud identity groups memberships list`
2. Removes each member via `gcloud identity groups memberships delete`
3. Requires manual confirmation (`Type 'yes' to continue`)

## Managing Role-to-Group Mappings via UI

Admins can create and edit role-to-group mappings directly from the Applications page:

1. **During application creation**: Each role entry in the "Add Application" form includes a Google Group dropdown populated from synced workspace groups.
2. **Editing an existing role**: Click the pencil icon on any role card in the expanded application view. The "Edit Role" dialog allows changing the name, description, and Google Group.
3. **Revocation on group change**: When an admin changes or removes a role's group mapping, all active `user_roles` for that role are automatically revoked via `AccessEventService.PublishRevoked()` and `RoleRepository.RevokeFromUser()`. An audit log entry records the mapping change.
4. **API endpoints**:
   - `GET /api/v1/applications/{id}/group-mappings` — list all mappings for an application
   - `GET /api/v1/roles/{id}/group-mapping` — get the mapping for a specific role
   - `PATCH /api/v1/roles/{id}` with `google_group_email` — create, update, or remove a mapping

## Extending to Other Applications

To add group-based access for a new application:

1. **IT creates the Google Workspace group**
2. **Add the team key** to the GCP module's `teams` variable in `terraform/environments/dev/gcp.tf`
3. **Run terraform** to read the new group; sync worker imports it automatically
4. **Verify mappings** appear in the database (`application_group_mappings` table)
5. The access request workflow automatically handles the rest via `AccessEventService`

Alternatively, admins can skip Terraform and create mappings directly via the Applications page UI (see above).

## Audit Trail

All group operations are logged to the `audit_logs` table:

| Action | When |
|--------|------|
| `group.provisioning_pending` | Provisioning request logged (pending IT fulfillment) |
| `group.access_granted` | Access grant event recorded after approval |
| `group.access_revoked` | Access revocation event recorded |
| `group.access_expired` | Access expiration event recorded |
| `role.group_mapping_changed` | Admin changed a role's Google group mapping (includes previous/new group in metadata) |

Each audit entry includes `user_email`, `group_email`, `application_id`, and `role_id` in the metadata.
