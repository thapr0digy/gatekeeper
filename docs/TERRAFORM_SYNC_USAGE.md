# Terraform Sync System Usage Guide

## Overview

The terraform sync system automatically syncs GitHub teams and Google Workspace groups from your terraform configuration into Gatekeeper's database. This allows infrastructure teams to manage team definitions in terraform while Gatekeeper handles access requests and approvals.

## How It Works

1. **Infrastructure Team** defines teams and repositories in `terraform/environments/dev/main.tf`
2. **Terraform Apply** creates the teams in GitHub/Google Workspace
3. **Gatekeeper Sync** automatically detects new teams and creates corresponding roles
4. **Users** can then request access to these roles via Gatekeeper UI

## Quick Start

### 1. Configure Terraform

Your terraform configuration is already set up in:
- `terraform/modules/github/` - GitHub module with team management
- `terraform/environments/dev/main.tf` - Development environment using the module

### 2. Configure Environment Variables

Add these to your backend `.env` file:

```bash
# Terraform Sync Configuration
TERRAFORM_DIR=./terraform/environments/dev
TERRAFORM_SYNC_INTERVAL=5m
TERRAFORM_AUTO_CREATE_APPS=true
TERRAFORM_SYNC_DRY_RUN=false
TERRAFORM_BINARY=terraform

# GitHub Configuration
GITHUB_TOKEN=your_github_token
GITHUB_ORG=your_organization
```

See `.env.example` for complete environment variable reference including `TERRAFORM_DIR`, `TERRAFORM_SYNC_INTERVAL`, `TERRAFORM_AUTO_CREATE_APPS`, `TERRAFORM_SYNC_DRY_RUN`, `TERRAFORM_BINARY`, and `GITHUB_ORG`.

### 3. Apply Terraform Configuration

```bash
cd terraform/environments/dev
terraform init
terraform plan
terraform apply
```

### 4. Start Gatekeeper

The sync will run automatically when Gatekeeper starts:

```bash
cd backend
go run ./cmd/server
```

### 5. Monitor Sync Status

Check sync status via API:

```bash
# Get sync status (requires admin token)
curl -H "Authorization: Bearer $ADMIN_TOKEN" \
     http://localhost:8080/api/v1/admin/integrations/sync/status

# Trigger manual sync
curl -X POST \
     -H "Authorization: Bearer $ADMIN_TOKEN" \
     http://localhost:8080/api/v1/admin/integrations/sync
```

## Adding New Teams

### 1. Update Terraform Configuration

Edit `terraform/environments/dev/main.tf`:

```hcl
roles = {
  # Existing teams...

  "new-team" = {
    description = "Description of the new team"
    privacy     = "closed"
  }
}

repository_access = {
  # Existing access...

  "new-team" = [
    { repository = "gatekeeper", permission = "push" }
  ]
}
```

### 2. Apply Terraform

```bash
cd terraform/environments/dev
terraform plan   # Review changes
terraform apply  # Create the team
```

### 3. Sync to Gatekeeper

The sync happens automatically every 5 minutes, or trigger manually:

```bash
curl -X POST \
     -H "Authorization: Bearer $ADMIN_TOKEN" \
     http://localhost:8080/api/v1/admin/integrations/sync
```

### 4. Verify in Gatekeeper

- Check `http://localhost:3000` - the new team should appear as a role
- Users can now request access to the new team
- Approvals work normally through the dual-approval workflow

## Sync Process Details

### What Gets Synced

- **GitHub Teams** → Gatekeeper Roles
- **Team Descriptions** → Role Descriptions
- **Team Hierarchy** → Parent/Child Role Relationships

### What Doesn't Get Synced

- **User Memberships** - Managed by Gatekeeper's approval workflow
- **Repository Access** - Defined in terraform, not managed by sync
- **Team Maintainers** - Defined in terraform

### Sync Behavior

- **New Teams**: Automatically creates corresponding Gatekeeper roles
- **Updated Teams**: Updates role descriptions and metadata
- **Deleted Teams**: Marked in database (roles remain for audit trail)
- **Applications**: Auto-creates GitHub application if missing

## API Endpoints

All terraform sync endpoints require admin privileges:

- `POST /api/v1/admin/integrations/sync` - Trigger manual sync
- `GET /api/v1/admin/integrations/sync/status` - Get sync status and resources
- `GET /api/v1/admin/integrations/resources` - List terraform resources
- `GET /api/v1/admin/integrations/operations` - List sync operations
- `GET /api/v1/admin/integrations/operations/{id}` - Get operation details

## Troubleshooting

### Sync Failures

Check logs for errors:
```bash
# Backend logs show sync operations
cd backend && go run ./cmd/server
```

Common issues:
- **Terraform not found**: Check `TERRAFORM_BINARY` environment variable
- **No terraform outputs**: Run `terraform apply` in the configured directory
- **Permission errors**: Ensure GitHub token has org admin permissions

### Manual Recovery

If sync gets out of sync, trigger a full resync:

```bash
curl -X POST \
     -H "Authorization: Bearer $ADMIN_TOKEN" \
     http://localhost:8080/api/v1/admin/integrations/sync
```

### Database Inspection

Check what teams were synced:

```bash
# Connect to PostgreSQL database (Docker container)
docker exec -it gatekeeper-postgres-1 psql -U gatekeeper -d gatekeeper

# Query terraform resources
SELECT * FROM terraform_resources WHERE provider = 'github';

# Query sync operations
SELECT * FROM terraform_sync_operations ORDER BY started_at DESC LIMIT 5;
```

## Configuration Reference

### Environment Variables

- `TERRAFORM_DIR` - Directory containing terraform configuration (default: `./terraform`)
- `TERRAFORM_SYNC_INTERVAL` - How often to sync (default: `5m`)
- `TERRAFORM_AUTO_CREATE_APPS` - Auto-create applications (default: `true`)
- `TERRAFORM_SYNC_DRY_RUN` - Test mode, don't make changes (default: `false`)
- `TERRAFORM_BINARY` - Terraform executable path (default: `terraform`)
- `GITHUB_ORG` - GitHub organization name for team sync

All environment variables should be defined in `.env.example` for reference.

### Required Terraform Outputs

The sync service expects these outputs from `terraform output -json`:

```json
{
  "github_teams": {
    "value": {
      "team-name": {
        "id": "123456",
        "name": "team-name",
        "description": "Team description",
        "external_id": "123456",
        "terraform_key": "team-name"
      }
    }
  }
}
```

This format is automatically provided by the GitHub module we've configured.