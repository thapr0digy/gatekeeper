# Database Schema

PostgreSQL schema for Gatekeeper access control platform. Schema is managed via embedded raw SQL migrations.

**Database Configuration:**
- PostgreSQL 15+ running in Docker container
- Connection: `postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable`
- Leverages PostgreSQL-specific features: arrays, GIN indexes, UUID generation
- Fresh installs auto-bootstrap all 39 tables via `000000_bootstrap.up.sql`
- Existing databases run incremental migrations on startup
- GORM is used as a query layer only (not for schema management)

## Core Tables

### Users Table
Stores employee data synced from Google Workspace and Rippling HRIS.

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    google_id VARCHAR(255) UNIQUE NOT NULL,
    rippling_id VARCHAR(255) UNIQUE,
    git_hub_username VARCHAR(255),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    department VARCHAR(100),
    job_title VARCHAR(100),
    manager_id UUID REFERENCES users(id),
    employment_status VARCHAR(50), -- 'active', 'inactive', 'terminated'
    start_date DATE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Key Fields:**
- `git_hub_username` - Used for automated access revocation
- `manager_id` - Self-referential FK for org hierarchy
- `employment_status` - Synced from Rippling to trigger deactivation

### Applications Table
Third-party applications and systems with intelligent three-factor criticality classification and multiple system owners.

```sql
CREATE TABLE applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    app_type VARCHAR(50), -- 'github', 'google_workspace', 'custom'
    external_id VARCHAR(255), -- ID in external system (GitHub repo, etc.)
    owner_ids text[], -- PostgreSQL array of owner user IDs (replaces owner_id)
    requires_approval BOOLEAN DEFAULT true,
    is_active BOOLEAN DEFAULT true,

    -- Three-Factor Criticality Classification
    data_sensitivity VARCHAR(50) DEFAULT 'none', -- 'pii', 'phi', 'financial', 'credentials', 'source_code', 'internal_business', 'infrastructure', 'public', 'none'
    tool_type VARCHAR(50) DEFAULT 'external',     -- 'internal', 'external'
    business_criticality VARCHAR(50) DEFAULT 'important', -- 'mission_critical', 'important', 'nice_to_have'

    -- Derived Risk Assessment (auto-calculated from three factors)
    criticality_level VARCHAR(50),               -- 'critical', 'sensitive', 'standard'
    max_access_duration_hours INTEGER,           -- Maximum access duration based on risk
    default_access_duration_hours INTEGER,       -- Default access duration

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT applications_owner_ids_not_empty CHECK (array_length(owner_ids, 1) > 0)
);
```

**Three-Factor Classification Fields:**
- `data_sensitivity` - Type of data accessed by application
- `tool_type` - Whether tool is internal or external to organization
- `business_criticality` - Operational importance of the application
- `criticality_level` - Auto-calculated final risk level
- `max_access_duration_hours` - Auto-calculated maximum access duration
- `default_access_duration_hours` - Auto-calculated default access duration

**Multiple Owners Support:**
- `owner_ids` - PostgreSQL text array of user IDs who can approve access requests
- Supports distributed ownership with multiple approvers per application
- Constraint ensures at least one owner is always assigned
- Enables shared responsibility and reduces single points of failure

**Key Fields:**
- `owner_ids` - PostgreSQL array of application owner user IDs who can approve requests
- `app_type` - Determines which integration to use for provisioning. Applications with `app_type = 'google_workspace'` are internal infrastructure and excluded from user-facing API endpoints (application list and user roles).
- `is_active` - Whether users can request access to this application

### Roles Table
Application-specific roles with optional Terraform management.

```sql
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID REFERENCES applications(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    terraform_resource VARCHAR(255), -- Reference to Terraform resource (optional)
    permission TEXT, -- JSON permissions object
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Key Fields:**
- `application_id` - Links role to specific application
- `terraform_resource` - Optional reference to Terraform-managed resource
- `permission` - JSON object defining specific permissions
- `is_active` - Whether role can be assigned to users

### User-Role Assignments
Actual access assignments for users.

```sql
CREATE TABLE user_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    granted_by UUID REFERENCES users(id),
    granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    UNIQUE(user_id, role_id)
);
```

**Key Fields:**
- `granted_by` - Tracks who approved the access
- `expires_at` - Optional expiration for temporary access
- `is_active` - Soft delete for historical tracking

### Access Requests Table
Employee-initiated requests with dual approval workflow (manager + application owner).

```sql
CREATE TABLE access_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    requester_id UUID REFERENCES users(id) NOT NULL,
    role_id UUID REFERENCES roles(id) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'approved', 'rejected', 'revoked', 'expired'
    justification TEXT NOT NULL,
    requested_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,

    -- Manager Approval
    manager_status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'approved', 'rejected'
    manager_reviewed_by UUID REFERENCES users(id),
    manager_reviewed_at TIMESTAMP,
    manager_notes TEXT,

    -- Application Owner Approval
    owner_status VARCHAR(50) DEFAULT 'pending',   -- 'pending', 'approved', 'rejected'
    owner_reviewed_by UUID REFERENCES users(id),
    owner_reviewed_at TIMESTAMP,
    owner_notes TEXT,

    -- Legacy fields (for backward compatibility)
    reviewed_by UUID REFERENCES users(id),
    reviewed_at TIMESTAMP,
    review_notes TEXT,
    rejection_message TEXT,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Status Values:**
- `pending` - Awaiting one or both approvals
- `approved` - Both approvals received, access granted
- `rejected` - Rejected by manager or application owner
- `revoked` - Access revoked after being granted
- `expired` - Request expired due to time limits

**Dual Approval Process:**
Both `manager_status` and `owner_status` must be "approved" for final approval.

### Audit Logs Table
Complete audit trail for compliance.

```sql
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50),
    resource_id VARCHAR(255),
    metadata TEXT,
    ip_address VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Common Actions:**
- `request_access`
- `approve_request`
- `deny_request`
- `revoke_access`
- `user_deactivated`
- `login`
- `logout`

## Indexes

Performance indexes for common queries:

```sql
-- User indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_google_id ON users(google_id);
CREATE INDEX idx_users_rippling_id ON users(rippling_id);

-- Application indexes (multiple owners support)
CREATE INDEX idx_applications_owner_ids ON applications USING GIN(owner_ids);

-- Role indexes
CREATE INDEX idx_roles_application_id ON roles(application_id);

-- User role indexes
CREATE INDEX idx_user_roles_user_id ON user_roles(user_id);
CREATE INDEX idx_user_roles_role_id ON user_roles(role_id);

-- Access request indexes
CREATE INDEX idx_access_requests_requester_id ON access_requests(requester_id);
CREATE INDEX idx_access_requests_role_id ON access_requests(role_id);

-- Audit log indexes
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);

-- Refresh token indexes
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
```

## Migration Files

See `docs/development-guide.md` for complete migration file examples.

**Create migration:**
```bash
# Up migration
backend/migrations/000001_initial_schema.up.sql

# Down migration
backend/migrations/000001_initial_schema.down.sql
```

### Refresh Tokens Table
JWT refresh token management for secure authentication.

```sql
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Key Fields:**
- `user_id` - Links token to specific user
- `token_hash` - Hashed refresh token for security
- `expires_at` - Token expiration timestamp

**Note:** Schema is applied automatically via embedded raw SQL migrations on server startup. Fresh installs run the bootstrap migration; existing databases run incremental migrations. PostgreSQL runs in a Docker container (see `docker-compose.yml`). No manual migration step needed.

## Database Schema Changes for Multiple Owners

### Migration Overview
The applications table has been migrated from single owner to multiple owners using PostgreSQL arrays:

**Changes Made:**
- **Removed**: `owner_id` (single owner foreign key)
- **Added**: `owner_ids` text[] (multiple owners array)
- **Index**: GIN index on `owner_ids` for efficient array queries
- **Constraint**: At least one owner required (`array_length(owner_ids, 1) > 0`)

### PostgreSQL Array Operations
The system uses PostgreSQL-specific array operations for efficient owner queries:

```sql
-- Check if user is an owner of application
SELECT * FROM applications WHERE ? = ANY(applications.owner_ids);

-- Find all applications owned by a user
SELECT * FROM applications WHERE owner_ids @> ARRAY[?];

-- Update owners (replace entire array)
UPDATE applications SET owner_ids = ? WHERE id = ?;
```

### Performance Benefits
- **GIN Index**: Provides efficient lookups for array membership testing
- **Native PostgreSQL Arrays**: Better performance than junction tables for this use case
- **Atomic Updates**: Owner arrays can be updated atomically without foreign key constraints

### Data Integrity
- **Non-empty Constraint**: Ensures applications always have at least one owner
- **UUID Validation**: All owner_ids must reference valid user UUIDs
- **Migration Safety**: Existing single owners automatically converted to arrays

## Application Group Mappings Table

Maps application roles to Google Workspace groups for group-based access control.

```sql
CREATE TABLE application_group_mappings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    google_group_email VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(application_id, role_id)
);
CREATE INDEX idx_application_group_mappings_app_role ON application_group_mappings(application_id, role_id);
CREATE INDEX idx_application_group_mappings_group_email ON application_group_mappings(google_group_email);
```

**Key Fields:**
- `application_id` + `role_id` - Unique pair mapping one role to one Google group
- `google_group_email` - The Google Workspace group email (e.g. `github-dev-team@lindosecurity.com`)

**Seeded on startup** for the GitHub application with the naming convention `github-<team>@<domain>`.

## Entity Relationships

```
users (1) ─── (many) access_requests (as requester)
users (1) ─── (many) access_requests (as manager_reviewer)
users (1) ─── (many) access_requests (as owner_reviewer)
users (1) ─── (many) user_roles
users (many) ─── (many) applications (as owners - array relationship)
users (1) ─── (many) users (as manager - self-referential)
users (1) ─── (many) refresh_tokens
users (1) ─── (many) audit_logs

applications (1) ─── (many) roles
applications (1) ─── (many) access_requests (via role)
applications (1) ─── (many) application_group_mappings

roles (1) ─── (many) user_roles
roles (1) ─── (many) access_requests
roles (1) ─── (many) application_group_mappings
```

## Three-Factor Classification Schema

The applications table uses a three-dimensional classification system:

```
Data Sensitivity × Tool Type × Business Criticality = Final Risk Assessment

Examples:
- PII + External + Mission-Critical → Critical (12h)
- Source Code + External + Important → Critical (24h)
- Infrastructure + Internal + Important → Sensitive (1wk)
- Public + Internal + Nice-to-Have → Standard (3wk)
```

**Auto-calculated fields:**
- `criticality_level` - Derived from the three factors
- `max_access_duration_hours` - Maximum allowed access duration
- `default_access_duration_hours` - Default access duration for requests

## Data Integrity

- **Cascading Deletes**: Application and role deletions cascade to mappings
- **Unique Constraints**: Prevent duplicate user-role and app-role assignments
- **Foreign Keys**: Maintain referential integrity
- **Indexes**: Optimize query performance
- **Timestamps**: Track all data changes
