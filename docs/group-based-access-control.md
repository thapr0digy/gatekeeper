# Google Workspace Group-Based Access Control

## Overview

Gatekeeper manages application access through Google Workspace groups. When a user's access request is approved, Gatekeeper triggers a Terraform operation to add the user to the corresponding Google Workspace group. Access revocation and expiration remove the user from the group.

**Current pilot:** GitHub application on `lindosecurity.com`.

## Architecture

```
Access Request Approved
        │
        ▼
AccessEventService.PublishGranted()
        │
        ├── Looks up ApplicationGroupMapping (role → Google group)
        ├── Gets user email from UserRepository
        ├── Calls TerraformService.AddUserToGroup()
        └── Creates audit log entry
```

### Components

| Component | File | Purpose |
|-----------|------|---------|
| `ApplicationGroupMapping` | `models/application_group_mapping.go` | Maps app roles to Google group emails |
| `ApplicationGroupMappingRepository` | `repositories/application_group_mapping_repository.go` | CRUD for group mappings |
| `AccessEventService` | `services/access_event_service.go` | Orchestrates grant/revoke/expire events |
| `TerraformService` (group ops) | `services/terraform_service.go` | Executes Terraform for group membership |
| `GroupScriptsHandler` | `handlers/group_scripts.go` | Generates gcloud scripts for admins |
| `SeedService` | `services/seed_service.go` | Seeds GitHub group mappings on startup |

### Data Flow

1. **Seed phase** (server startup): `SeedService` creates `application_group_mappings` entries for GitHub roles using the `github-<team>@<domain>` naming convention
2. **Request phase**: User submits access request for a role → dual approval workflow
3. **Grant phase**: On approval, `AccessEventService.PublishGranted()` resolves the mapping and calls Terraform to add the user to the Google group
4. **Revoke/Expire phase**: `PublishRevoked()` or `PublishExpired()` removes the user from the Google group

## Configuration

### Required Environment Variables

```bash
# Google Workspace domain for group email generation
GOOGLE_DOMAIN=lindosecurity.com

# Terraform working directory (for group operations)
TERRAFORM_DIR=./terraform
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

### 1. Create Google Workspace Groups

Admins can get the gcloud commands from the UI at `/admin/group-scripts` or run them manually:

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

### 2. Verify Groups Exist

Use the "Verify Groups" tab in the admin UI, or run:

```bash
gcloud identity groups describe "github-dev-team@lindosecurity.com" --quiet
```

### 3. Confirm Seed Data

On server startup, `SeedService` automatically creates `application_group_mappings` for all GitHub roles with a `GroupPrefix`. Check the server logs:

```
Seed: created group mapping github-dev-team@lindosecurity.com (id=...)
Seed: created group mapping github-infra-team@lindosecurity.com (id=...)
```

## Testing

### Manual Testing with testuser1@lindosecurity.com

1. **Start the server** and confirm seed logs show group mapping creation
2. **Log in as testuser1@lindosecurity.com**
3. **Create an access request** for a GitHub role (e.g. `dev-team`)
4. **Approve the request** as a manager and owner
5. **Verify** the Terraform operation log shows `AddUserToGroup` was called
6. **Check audit logs** for `group.access_granted` entries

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

## Extending to Other Applications

To add group-based access for a new application:

1. **Define roles** in `SeedService` with `GroupPrefix` values
2. **Create Google Workspace groups** using the admin UI scripts
3. **Verify mappings** appear in the database (`application_group_mappings` table)
4. The access request workflow automatically handles the rest via `AccessEventService`

## Audit Trail

All group operations are logged to the `audit_logs` table:

| Action | When |
|--------|------|
| `group.access_granted` | User added to Google group after approval |
| `group.access_revoked` | User removed from Google group on revocation |
| `group.access_expired` | User removed from Google group on expiration |

Each audit entry includes `user_email`, `group_email`, `application_id`, and `role_id` in the metadata.
