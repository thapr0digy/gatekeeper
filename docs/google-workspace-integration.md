# Google Workspace Integration Plan

## Context

Gatekeeper currently has foundational Google OAuth2 authentication and basic Workspace API client capabilities, but lacks comprehensive Google Workspace integration for organizational management. The current system handles individual user authentication via Google SSO but doesn't leverage Google Workspace's organizational structure (groups, org units, directory data) for access control and user management.

**Why this change is needed:**
- Google Workspace is the source of truth for organizational structure in most enterprises
- Groups and organizational units are natural building blocks for access control policies
- Real-time synchronization prevents data drift and ensures access decisions are based on current org structure
- Automated provisioning based on group membership reduces operational overhead
- Enhanced permission models enable delegation and scaling of access management

**Current limitations:**
- Groups only tracked via Terraform resources, not as first-class entities
- No real-time synchronization of organizational changes
- Simple boolean admin permissions prevent delegation
- Manual application-to-role mapping creates operational bottlenecks
- No organizational unit hierarchy for policy enforcement

## Implementation Approach

### Phase 1: Essential Foundation (Weeks 1-2)

**Core Models & Database Schema:**
- `WorkspaceGroup` model with PostgreSQL array optimizations following existing patterns from `backend/internal/models/user.go`
- `WorkspaceGroupMember` junction table for membership tracking
- `WorkspaceOrgUnit` model for hierarchical organizational units
- `WorkspaceSyncStatus` for monitoring and observability
- Performance indexes using GIN arrays following multiple owners pattern

**Repository Layer:**
- `WorkspaceGroupRepository` interface following patterns from `backend/internal/repositories/user_repository.go`
- Bulk operations for efficient synchronization
- Query optimization for membership and hierarchy lookups

**Enhanced Workspace Client:**
- Extend existing `backend/internal/integrations/google/workspace.go` with org unit support
- Add individual user/group lookup methods
- Maintain existing pagination and error handling patterns

**Sync Service:**
- `WorkspaceSyncService` for orchestrating all Google Workspace data synchronization
- Comprehensive sync tracking and error reporting
- Foundation for real-time organizational data updates

### Phase 2: Enhanced Functionality (Weeks 3-4)

**User Model Extensions:**
- Add Workspace-specific attributes (org unit, employee ID, location)
- Organizational unit relationships
- Enhanced employment status tracking (active, suspended, terminated)

**Permission Model Enhancement:**
- Replace simple `IsAdmin` boolean with role-based permissions system
- Granular permissions for different administrative functions
- Support for resource-level access control

**API Endpoints:**
- RESTful workspace endpoints following patterns from `backend/internal/handlers/users.go`
- Group management and membership APIs
- Sync status and monitoring endpoints

**Frontend Components:**
- Group browser and management UI following patterns from `frontend/src/components/users/`
- Organizational unit hierarchy visualization
- Real-time sync status dashboard

### Phase 3: Advanced Features (Weeks 5-6)

**Application Auto-Provisioning:**
- Automatic role creation from Google Workspace groups
- Group-to-application mapping rules
- Bulk provisioning workflows

**Group-Based Approval Workflows:**
- Extend access request system to support group-based approvals
- Multi-level approval chains based on organizational structure
- Group owner authorization capabilities

**Enhanced Sync Service:**
- Delta synchronization for efficiency
- Conflict resolution between data sources
- Rollback capabilities and audit trails

## Critical Files to Create/Modify

1. **`backend/internal/models/workspace.go`** - Core models for WorkspaceGroup, WorkspaceOrgUnit, WorkspaceGroupMember, and WorkspaceSyncStatus following existing GORM patterns

2. **`backend/internal/repositories/workspace_repository.go`** - Repository interfaces and implementations for workspace entities using existing pagination and filter patterns

3. **`backend/internal/services/workspace_sync.go`** - Central sync service orchestrating all Google Workspace data operations with comprehensive error handling and metrics

4. **`backend/internal/handlers/workspace.go`** - RESTful API endpoints for group management, org units, and sync operations following existing handler patterns

5. **`backend/migrations/000007_workspace_integration_foundation.up.sql`** - Database schema for workspace entities with proper indexes and foreign key constraints

6. **Extend `backend/internal/integrations/google/workspace.go`** - Add org unit support and individual lookup methods to existing client

7. **`backend/internal/models/user.go` (modify)** - Add org unit relationships and Workspace-specific attributes

8. **`frontend/src/components/workspace/`** - New directory with GroupList, GroupDetails, SyncStatus, and OrgUnitTree components

## Database Schema Additions

```sql
-- Core workspace entities
CREATE TABLE workspace_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_group_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    direct_members_count INTEGER DEFAULT 0,
    group_type VARCHAR(50) DEFAULT 'user',
    is_active BOOLEAN DEFAULT true,
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE workspace_group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id UUID REFERENCES workspace_groups(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    member_type VARCHAR(20) DEFAULT 'MEMBER',
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, user_id)
);

CREATE TABLE workspace_org_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_org_unit_id VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    org_unit_path TEXT NOT NULL,
    parent_org_unit_id UUID REFERENCES workspace_org_units(id),
    is_active BOOLEAN DEFAULT true,
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Performance indexes
CREATE INDEX idx_workspace_groups_email ON workspace_groups(email);
CREATE INDEX idx_workspace_group_members_user ON workspace_group_members(user_id);
CREATE INDEX idx_workspace_org_units_path ON workspace_org_units(org_unit_path);
```

## Existing Patterns to Follow

**Repository Pattern:** Follow `backend/internal/repositories/user_repository.go` with interface definitions, context usage, and GORM preloading

**Model Structure:** Follow `backend/internal/models/user.go` with UUID primary keys, GORM tags, and before-create hooks

**API Handlers:** Follow `backend/internal/handlers/users.go` with RESTful patterns, pagination, and consistent error handling

**Multiple Owners Pattern:** Leverage existing PostgreSQL array pattern for group memberships with GIN indexes

**Integration Clients:** Extend existing `backend/internal/integrations/google/workspace.go` client patterns with proper error wrapping and context handling

## API Design

```
GET    /api/v1/workspace/groups                    # List groups with pagination
GET    /api/v1/workspace/groups/{id}               # Get group details
GET    /api/v1/workspace/groups/{id}/members       # Get group members
POST   /api/v1/workspace/sync                      # Trigger sync
GET    /api/v1/workspace/sync/status              # Get sync status
GET    /api/v1/workspace/org-units                # List org units
GET    /api/v1/users/{id}/groups                  # Get user's groups
```

## Verification Plan

**Phase 1 Verification:**
1. **Database Setup:** Run migrations and verify all tables created with proper indexes
2. **Basic Sync:** Execute full workspace sync and verify groups/users are created
3. **API Testing:** Test all workspace endpoints return proper data with pagination
4. **Group Membership:** Verify user-group associations work correctly

**Phase 2 Verification:**
1. **Enhanced Permissions:** Test role-based access control with granular permissions
2. **User Attributes:** Verify org unit relationships and extended user data
3. **Frontend Components:** Test group browser and sync status dashboard

**Phase 3 Verification:**
1. **Auto-Provisioning:** Test automatic role creation from groups
2. **Advanced Sync:** Verify delta sync and conflict resolution
3. **Approval Workflows:** Test group-based approval chains

**End-to-End Testing:**
- Create test Google Workspace groups and verify they sync properly
- Test user joining/leaving groups triggers appropriate access changes
- Verify sync status monitoring and error reporting works correctly
- Test API performance with large datasets (1000+ groups, 10000+ users)

## Success Metrics

- **Sync Performance:** Full organization sync completes within 10 minutes for 10,000 users
- **API Response Times:** Workspace endpoints respond within 200ms for paginated requests
- **Data Accuracy:** 100% accuracy between Google Workspace and Gatekeeper group memberships
- **Operational Efficiency:** 80% reduction in manual access provisioning through group-based rules