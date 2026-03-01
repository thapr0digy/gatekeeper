# Terraform Sync System

## Overview

The Terraform Sync System automatically synchronizes infrastructure definitions from Terraform with Gatekeeper's access control database. This enables Infrastructure teams to define teams, groups, and access structures in version-controlled Terraform code, while Gatekeeper manages the access request workflows and user assignments.

## Architecture

### Core Principle

**Infrastructure as Code** → **Access Management as Service**

- **Infrastructure Teams**: Define teams/groups in Terraform (source of truth)
- **Gatekeeper**: Manages access requests, approvals, and user assignments
- **Sync Service**: Keeps both systems in sync automatically

### System Components

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Terraform     │    │   Gatekeeper     │    │   External      │
│   Configuration │────│   Sync Service   │────│   Systems       │
│                 │    │                  │    │   (GitHub, etc) │
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
    terraform.tf            Database Models         GitHub Teams
    github teams            terraform_resources     Google Groups
    google groups           roles, applications          etc.
```

### Data Flow

1. **Infrastructure Definition**: Teams defined in `terraform/environments/dev/main.tf`
2. **Terraform Apply**: Creates teams in GitHub/Google Workspace
3. **Gatekeeper Sync**: Reads terraform outputs, syncs to database
4. **Access Requests**: Users request access to roles via Gatekeeper UI
5. **Approval Workflow**: Standard dual-approval process
6. **Provision Access**: Gatekeeper grants access to external systems

## Implementation Details

### Database Schema

#### `terraform_resources` Table
Tracks infrastructure resources managed by Terraform:

```sql
CREATE TABLE terraform_resources (
    id UUID PRIMARY KEY,
    provider VARCHAR(50),           -- 'github', 'google_workspace'
    resource_type VARCHAR(100),     -- 'team', 'group', 'repository'
    terraform_key VARCHAR(255),     -- Key from terraform outputs
    external_id VARCHAR(255),       -- Provider's ID (team.id, group.id)
    name VARCHAR(255),              -- Human readable name
    description TEXT,
    parent_resource_id UUID,
    metadata JSONB,                 -- Provider-specific metadata
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

#### `terraform_sync_operations` Table
Audit trail of all sync operations:

```sql
CREATE TABLE terraform_sync_operations (
    id UUID PRIMARY KEY,
    operation_type VARCHAR(50),     -- 'sync_all', 'sync_provider'
    provider VARCHAR(50),           -- specific provider or NULL
    status VARCHAR(50),             -- 'running', 'completed', 'failed'
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    duration_ms INTEGER,
    resources_created INTEGER,
    resources_updated INTEGER,
    resources_deleted INTEGER,
    roles_created INTEGER,
    roles_updated INTEGER,
    error_message TEXT,
    triggered_by VARCHAR(50),       -- 'manual', 'scheduled', 'startup'
    metadata JSONB
);
```

#### Enhanced `roles` Table
Added terraform sync fields to existing roles:

```sql
ALTER TABLE roles ADD COLUMN terraform_key VARCHAR(255);
ALTER TABLE roles ADD COLUMN external_resource_id VARCHAR(255);
ALTER TABLE roles ADD COLUMN parent_role_id UUID;
ALTER TABLE roles ADD COLUMN sync_status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE roles ADD COLUMN last_synced_at TIMESTAMP;
```

### Core Services

#### TerraformSyncService
Main orchestration service that:
- Executes `terraform output -json` to read infrastructure state
- Parses terraform outputs for GitHub teams and Google Workspace groups
- Creates/updates `TerraformResource` records in database
- Creates/updates corresponding `Role` and `Application` records
- Handles error scenarios and audit logging

#### TerraformSyncWorker
Background worker service that:
- Runs scheduled sync operations (default: every 5 minutes)
- Provides manual sync triggers via API
- Manages worker lifecycle (start/stop/status)
- Implements graceful error handling and retry logic

#### Provider Strategy Pattern
Extensible provider system for different infrastructure providers:

```go
type ProvisioningStrategy interface {
    ProvisionUserRole(user *User, role *Role, operation *TerraformOperation) error
    GetProviderType() string
    IsSupported(application *Application) bool
}
```

Current implementations:
- **GitHubProvisioningStrategy**: GitHub teams and repository access
- **GoogleWorkspaceProvisioningStrategy**: Google Workspace groups

## Configuration

### Environment Variables

```bash
# Terraform Sync Configuration
TERRAFORM_DIR=./terraform/environments/dev
TERRAFORM_SYNC_INTERVAL=5m
TERRAFORM_AUTO_CREATE_APPS=true
TERRAFORM_SYNC_DRY_RUN=false
TERRAFORM_BINARY=terraform

# Required for providers
GITHUB_TOKEN=your_github_token
GITHUB_ORG=your_organization
GOOGLE_SERVICE_ACCOUNT_FILE=path/to/service-account.json
```

### Terraform Structure

```
terraform/
├── modules/
│   ├── github/
│   │   ├── main.tf          # GitHub team management
│   │   ├── variables.tf     # Input variables
│   │   └── outputs.tf       # Outputs for Gatekeeper sync
│   └── google-workspace/
│       ├── main.tf          # Google groups management
│       ├── variables.tf
│       └── outputs.tf
└── environments/
    ├── dev/
    │   ├── main.tf          # Development environment
    │   ├── variables.tf
    │   └── terraform.tfvars # Variable values
    ├── staging/
    └── prod/
```

## Usage Workflows

### Adding New Teams

#### 1. Update Terraform Configuration

Edit `terraform/environments/dev/main.tf`:

```hcl
module "github_roles" {
  source = "../../modules/github"

  roles = {
    # Existing roles...

    "ml-engineering" = {
      description = "Machine Learning Engineering Team"
      privacy     = "closed"
      parent_team = null
    }

    "ml-research" = {
      description = "ML Research Sub-team"
      privacy     = "closed"
      parent_team = "ml-engineering"
    }
  }

  repository_access = {
    "ml-engineering" = [
      { repository = "ml-platform", permission = "admin" },
      { repository = "data-pipeline", permission = "push" }
    ]
    "ml-research" = [
      { repository = "research-experiments", permission = "push" }
    ]
  }
}
```

#### 2. Apply Terraform Changes

```bash
cd terraform/environments/dev
terraform plan    # Review changes
terraform apply   # Create teams in GitHub
```

#### 3. Sync to Gatekeeper

**Automatic**: Wait up to 5 minutes for scheduled sync

**Manual**: Trigger immediate sync:
```bash
curl -X POST \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  http://localhost:8080/api/v1/admin/integrations/sync
```

#### 4. Verify Sync

Check that roles appear in Gatekeeper:
```bash
curl -H "Authorization: Bearer $ADMIN_TOKEN" \
  http://localhost:8080/api/v1/admin/integrations/sync/status
```

### Managing Access Requests

Once teams are synced to Gatekeeper:

1. **Users** see new roles in the Gatekeeper UI
2. **Access Requests** work normally through dual-approval workflow
3. **Role Assignments** are managed by Gatekeeper (not Terraform)
4. **External Access** is provisioned through Gatekeeper's approval system

### Monitoring Sync Operations

#### View Sync Status
```bash
GET /api/v1/admin/integrations/sync/status
```

Response includes:
- Current sync worker status
- Recent sync operations
- Resource counts by provider
- Error information

#### View Detailed Operation History
```bash
GET /api/v1/admin/integrations/operations?limit=20
```

#### View Synced Resources
```bash
GET /api/v1/admin/integrations/resources?provider=github&resource_type=team
```

## API Reference

All terraform sync endpoints require admin privileges.

### Sync Management

#### `POST /api/v1/admin/integrations/sync`
Trigger manual terraform sync operation.

**Response**:
```json
{
  "status": "completed",
  "operation_id": "uuid",
  "duration": "2.5s",
  "resources_created": 3,
  "resources_updated": 1,
  "resources_deleted": 0,
  "roles_created": 3,
  "roles_updated": 1,
  "errors": [],
  "sync_time": "2026-02-04T10:30:00Z"
}
```

#### `GET /api/v1/admin/integrations/sync/status`
Get current sync status and worker information.

**Response**:
```json
{
  "resources": {
    "github": [
      {
        "id": "uuid",
        "terraform_key": "backend_developers",
        "name": "backend-developers",
        "resource_type": "team",
        "external_id": "123456",
        "created_at": "2026-02-04T10:00:00Z"
      }
    ]
  },
  "total_resources": 8,
  "recent_operations": [...],
  "worker_status": {
    "running": true
  }
}
```

### Resource Inspection

#### `GET /api/v1/admin/integrations/resources`
List terraform resources with optional filtering.

**Query Parameters**:
- `provider` - Filter by provider (github, google_workspace)
- `resource_type` - Filter by resource type (team, group, repository)

#### `GET /api/v1/admin/integrations/operations`
List terraform sync operations with pagination.

**Query Parameters**:
- `limit` - Number of operations to return (max 100)

#### `GET /api/v1/admin/integrations/operations/{id}`
Get detailed information about a specific sync operation.

## Sync Behavior Details

### Resource Lifecycle

#### New Resources (Terraform → Gatekeeper)
1. **Detected**: Found in terraform output, not in database
2. **TerraformResource Created**: Added to `terraform_resources` table
3. **Role Created**: Corresponding role created in `roles` table
4. **Application Created**: Provider application auto-created if missing

#### Updated Resources
1. **Changes Detected**: Name/description differs from terraform output
2. **TerraformResource Updated**: Metadata refreshed
3. **Role Updated**: Name/description synchronized
4. **Audit Logged**: Changes recorded

#### Deleted Resources (Terraform → Gatekeeper)
1. **Missing Detected**: In database but not in terraform output
2. **Marked Deleted**: Resource flagged but not removed (audit trail)
3. **Role Preserved**: Roles remain active for historical access records

### Error Handling

#### Terraform Command Failures
- **Network Issues**: Retry with exponential backoff
- **Command Not Found**: Log error, mark operation as failed
- **Invalid Output**: Skip malformed resources, continue with valid ones

#### Database Errors
- **Constraint Violations**: Log details, continue with other resources
- **Connection Issues**: Mark operation as failed, retry on next cycle

#### Provider API Failures
- **GitHub Rate Limits**: Respect rate limits, retry after delay
- **Authentication Errors**: Log error, require manual intervention

### Audit and Compliance

#### Complete Audit Trail
- All sync operations logged in `terraform_sync_operations`
- Resource changes captured with before/after snapshots
- User actions (manual triggers) recorded with user ID

#### Compliance Features
- **Immutable History**: Sync operations never deleted
- **Change Attribution**: All changes linked to terraform commits
- **Access Correlation**: Role assignments traceable to terraform definitions

## Troubleshooting

### Common Issues

#### Sync Not Running
**Symptoms**: No recent operations in `/admin/integrations/operations`

**Solutions**:
1. Check worker status: `GET /api/v1/admin/integrations/sync/status`
2. Verify environment variables are set
3. Check application logs for startup errors

#### Terraform Output Empty
**Symptoms**: `resources_created: 0` in all sync operations

**Solutions**:
1. Verify terraform configuration applied: `terraform show`
2. Check terraform outputs: `terraform output -json`
3. Ensure outputs contain expected `github_teams` structure

#### Teams Missing from Gatekeeper
**Symptoms**: Teams exist in GitHub but not in Gatekeeper roles

**Solutions**:
1. Trigger manual sync: `POST /api/v1/admin/integrations/sync`
2. Check sync operation errors: `GET /api/v1/admin/integrations/operations`
3. Verify terraform output format matches expected schema

#### Permission Errors
**Symptoms**: Sync operations fail with authentication errors

**Solutions**:
1. Verify GitHub token has admin permissions for organization
2. Check Google service account has directory admin access
3. Validate token/credential environment variables

### Diagnostic Commands

#### Check Terraform State
```bash
cd terraform/environments/dev
terraform output -json | jq '.github_teams.value'
```

#### Database Inspection
```sql
-- Check synced resources
SELECT provider, resource_type, name, terraform_key
FROM terraform_resources
ORDER BY provider, created_at;

-- Check sync operations
SELECT operation_type, status, started_at, duration_ms, error_message
FROM terraform_sync_operations
ORDER BY started_at DESC
LIMIT 10;

-- Check roles created from sync
SELECT name, terraform_key, sync_status, last_synced_at
FROM roles
WHERE terraform_key IS NOT NULL;
```

#### API Health Check
```bash
# Test sync service availability
curl -H "Authorization: Bearer $ADMIN_TOKEN" \
  http://localhost:8080/api/v1/admin/integrations/sync/status

# Test manual sync
curl -X POST \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  http://localhost:8080/api/v1/admin/integrations/sync
```

## Security Considerations

### Access Control
- **Admin Only**: All terraform sync endpoints require admin privileges
- **Audit Logging**: All manual operations logged with user attribution
- **Read-Only Sync**: Sync service never modifies terraform state

### Credential Management
- **Environment Variables**: Sensitive tokens stored in environment
- **Principle of Least Privilege**: Service accounts have minimal required permissions
- **Rotation Support**: Credential rotation doesn't require service restart

### Data Protection
- **Encrypted Storage**: Database encryption at rest (SQLite encryption)
- **Secure Transit**: HTTPS for all API communications
- **Audit Trail**: Immutable log of all sync operations

## Performance Characteristics

### Sync Performance
- **Typical Duration**: 1-5 seconds for 10-50 teams
- **Scalability**: Linear growth with number of teams
- **Memory Usage**: ~50MB additional overhead for sync service

### Resource Utilization
- **CPU**: Minimal during idle, moderate during sync operations
- **Network**: Burst usage during terraform output reading and API calls
- **Storage**: ~1KB per resource, ~5KB per sync operation

### Optimization Strategies
- **Incremental Sync**: Only processes changed resources
- **Concurrent Processing**: Multiple providers synced in parallel
- **Efficient Queries**: Database indexes on key lookup fields

## Extension Points

### Adding New Providers

To add support for additional infrastructure providers:

1. **Implement Provider Strategy**:
   ```go
   type NewProviderStrategy struct{}

   func (s *NewProviderStrategy) ProvisionUserRole(user *User, role *Role, operation *TerraformOperation) error {
       // Implementation for new provider
   }
   ```

2. **Add Terraform Module**: Create `terraform/modules/new-provider/`

3. **Update Environment Configuration**: Add provider to `terraform/environments/*/main.tf`

4. **Add Output Format**: Ensure provider outputs match expected schema

### Custom Sync Logic

The sync system is designed for extensibility:

- **Pre/Post Sync Hooks**: Add custom logic before/after sync operations
- **Resource Filtering**: Skip certain resources based on custom criteria
- **Custom Metadata**: Store provider-specific data in resource metadata
- **Notification Integration**: Send alerts on sync completion/failure

### Integration with External Systems

- **CI/CD Integration**: Trigger syncs from deployment pipelines
- **Monitoring Integration**: Export metrics to Prometheus/DataDog
- **Audit Integration**: Stream audit logs to SIEM systems
- **Backup Integration**: Automated backup of terraform state and sync data

## Migration and Rollback

### Migrating Existing Teams

If you have existing manually-created teams in Gatekeeper:

1. **Export Current State**: Back up existing roles
2. **Create Terraform Definitions**: Define teams in terraform
3. **Run Initial Sync**: Let sync service create terraform resource records
4. **Verify Mapping**: Ensure terraform teams map correctly to existing roles
5. **Clean Up**: Remove manual role creation processes

### Rollback Strategy

To disable terraform sync without losing data:

1. **Stop Worker**: Set `TERRAFORM_SYNC_INTERVAL=0` or stop service
2. **Preserve Data**: Keep terraform resource tables for audit
3. **Resume Manual Management**: Return to manual role creation if needed
4. **Data Export**: Export terraform resource data before cleanup

### Disaster Recovery

- **Database Backup**: Regular backups include terraform sync tables
- **Terraform State**: Ensure terraform state is backed up separately
- **Configuration Backup**: Version control terraform configurations
- **Recovery Testing**: Regularly test recovery procedures

## Future Enhancements

### Planned Features

1. **Bi-directional Sync**: Detect manual changes in external systems
2. **Approval Required Sync**: Require approval for certain terraform changes
3. **Drift Detection**: Alert when external state diverges from terraform
4. **Advanced Filtering**: More granular control over what gets synced
5. **Batch Operations**: Group multiple terraform changes into single sync

### Integration Opportunities

- **GitOps Integration**: Trigger syncs from git commits
- **Policy Enforcement**: Validate terraform changes against security policies
- **Cost Tracking**: Monitor infrastructure costs related to access management
- **Compliance Reporting**: Generate compliance reports from sync data

This terraform sync system provides a robust foundation for infrastructure-as-code driven access management while maintaining the flexibility and audit capabilities that Gatekeeper provides.