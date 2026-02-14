# Google Workspace Group-Based Access Control Implementation Design

**Date:** 2026-02-13
**Status:** Approved for Implementation
**Approach:** Hybrid Foundation (Approach C)
**Pilot:** GitHub Application with testuser1@lindosecurity.com

## Overview

Transform Gatekeeper to use Google Workspace group-based access control while preserving existing functionality. This design implements a hybrid approach that delivers immediate GitHub pilot results while building the architecture foundation for expanding to other applications.

## Context & Requirements

- **Security Compliance:** Pure Google Workspace group-based access control required
- **Timeline:** Phased rollout without urgent deadlines
- **Risk Management:** Low-risk applications first, starting with GitHub
- **Operational Constraints:** Read-only Google Workspace API, Terraform for group management
- **Domain:** lindosecurity.com with limited users (jeremy@, testuser1@)

## Architecture Decision: Hybrid Foundation

### Phase 1: GitHub Pilot (Immediate)
- Direct database → Terraform sync for group membership
- Event-ready service interfaces without NATS complexity
- Single application focus with proven patterns

### Phase 2: Event-Driven Expansion (Future)
- NATS event system implementation
- Multi-application support
- Real-time group membership management

### Benefits
- ✅ Rapid GitHub pilot deployment
- ✅ Future-ready architecture without initial complexity
- ✅ Natural commit boundaries for rollback safety
- ✅ Clean service interfaces enable easy NATS integration later

## Database Schema

### New Table: Application Group Mappings
```sql
CREATE TABLE application_group_mappings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID REFERENCES applications(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    google_group_email VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(application_id, role_id)
);
```

### Example GitHub Mappings
```
GitHub App | dev-team        | github-dev-team@lindosecurity.com
GitHub App | infra-team      | github-infra-team@lindosecurity.com
GitHub App | security-team   | github-security-team@lindosecurity.com
GitHub App | qa-team         | github-qa-team@lindosecurity.com
GitHub App | data-team       | github-data-team@lindosecurity.com
```

### Integration with Existing Models
- `UserRole` table unchanged - continues tracking role assignments
- `Application` model gains `GetGroupMappings()` method
- `Role` model gains `GetGoogleGroupEmail()` method via mapping
- Three-factor criticality system remains fully functional

## Service Architecture

### Access Event Service Interface
```go
type AccessEventService interface {
    PublishGranted(ctx context.Context, userID, roleID, applicationID string) error
    PublishRevoked(ctx context.Context, userID, roleID, applicationID string) error
    PublishExpired(ctx context.Context, userID, roleID, applicationID string) error
}
```

### Phase 1 Implementation (Direct Sync)
```go
func (s *directAccessEventService) PublishGranted(ctx context.Context, userID, roleID, applicationID string) error {
    // 1. Get group mapping for this role
    mapping := s.getGroupMapping(applicationID, roleID)

    // 2. Get user's email
    user := s.getUser(userID)

    // 3. Trigger Terraform to add user to Google group
    return s.terraformService.AddUserToGroup(ctx, user.Email, mapping.GoogleGroupEmail)
}
```

### Integration Points
1. **Access Request Handler**: After owner approval → `accessEventService.PublishGranted()`
2. **Expiration Service**: When access expires → `accessEventService.PublishExpired()`
3. **Manual Revocation**: Admin revokes → `accessEventService.PublishRevoked()`

## Data Flow

### Access Request to Group Membership
1. User requests `dev-team` role on GitHub application
2. Manager approval + Owner approval in existing workflow
3. `PublishGranted("user-id", "dev-team-role-id", "github-app-id")`
4. Service lookup: `dev-team` → `github-dev-team@lindosecurity.com`
5. Terraform adds user email to Google Workspace group
6. User gains GitHub access via group membership
7. Gatekeeper reads group membership for authorization decisions

### Time-Bound Access
- Existing expiration logic unchanged
- `PublishExpired()` removes user from Google group via Terraform
- Criticality-based duration limits preserved
- Audit trail maintained throughout

## Error Handling & Operations

### Failure Recovery
```go
type GroupSyncResult struct {
    Success     bool
    UserEmail   string
    GroupEmail  string
    Operation   string // "add", "remove"
    Error       string
    Timestamp   time.Time
}
```

### Error Scenarios
1. **Google API Failure**: Retry with exponential backoff, alert for manual intervention
2. **User Not Found**: Log warning, continue (user creation might be pending)
3. **Group Doesn't Exist**: Fail fast with clear error message
4. **Permission Denied**: Alert administrators, audit access issue

### Monitoring & Audit
- All group changes logged to existing `audit_logs` table
- Terraform metadata includes: `{"google_group": "github-dev-team@lindosecurity.com", "user_added": "user@lindosecurity.com"}`
- Success/failure rate dashboards
- Alerts on consecutive failures

### Rollback Strategy
1. **Database Level**: Reversible migrations
2. **Group Level**: Export memberships before changes
3. **User Level**: Remove individuals via Terraform
4. **Full Rollback**: Restore all memberships from backup

## Testing Strategy

### GitHub Pilot Testing
1. **Primary Test User**: testuser1@lindosecurity.com (actual domain user)
2. **Test Flow**:
   - Request access to GitHub dev-team role
   - Validate group membership addition
   - Confirm GitHub access works
   - Test expiration removes group membership
3. **Monitoring**: 1-2 week observation period before expansion

### Validation Checklist
- ✅ Group creation scripts generate correctly
- ✅ Group mappings populate from existing roles
- ✅ Access request workflow triggers group addition
- ✅ User gains actual GitHub access via group
- ✅ Expiration removes group membership correctly
- ✅ Manual revocation works
- ✅ Audit logs capture all operations
- ✅ Error scenarios handled gracefully

## Implementation Components

### Phase 1 Deliverables
1. **Database Migration**: `application_group_mappings` table
2. **Models & Repositories**: ApplicationGroupMapping with GORM integration
3. **Access Event Service**: Direct implementation with event-ready interface
4. **Enhanced Terraform Service**: Google Workspace group membership operations
5. **Group Creation Scripts**: gcloud commands for all GitHub teams
6. **Integration Points**: Wire into existing access request workflow

### Required Groups for GitHub Pilot
```bash
gcloud identity groups create github-dev-team@lindosecurity.com
gcloud identity groups create github-infra-team@lindosecurity.com
gcloud identity groups create github-security-team@lindosecurity.com
gcloud identity groups create github-qa-team@lindosecurity.com
gcloud identity groups create github-data-team@lindosecurity.com
gcloud identity groups create github-product-team@lindosecurity.com
gcloud identity groups create github-support-team@lindosecurity.com
```

## Future Phase 2: NATS Event System

### When to Implement
- After GitHub pilot validates the approach
- When expanding to 2+ applications
- When real-time synchronization becomes critical

### Components to Add
- NATS server infrastructure
- Event publishing/consumption workers
- Dead letter queue handling
- Event replay capabilities
- Multi-application coordination

### Migration Path
- Swap `AccessEventService` implementation
- Calling code remains unchanged
- Gradual rollout application by application
- Preserve all existing functionality

## Security Considerations

- **User Data Isolation**: No PII stored in Terraform state files
- **Group Access**: Read-only Google Workspace API maintained
- **Audit Trail**: Complete access history preserved
- **Rollback Safety**: Multiple recovery mechanisms
- **Permission Validation**: Groups existence verified before use

## Success Criteria

### Pilot Success
1. testuser1@lindosecurity.com successfully gains/loses GitHub access via groups
2. Zero disruption to existing access management
3. Complete audit trail of all group membership changes
4. Error handling validates and recovers correctly
5. Manual operations (sync, rollback) work as expected

### Architecture Success
1. Service interfaces cleanly separate concerns
2. Database design supports multi-application expansion
3. Terraform integration handles Google Workspace operations reliably
4. Clear path to NATS events without code changes
5. Operational tools provide visibility and control

## Approval & Next Steps

**Design Status**: ✅ Approved
**Next Action**: Create detailed implementation plan with step-by-step tasks
**Commit Strategy**: Major component completion triggers git commit for rollback safety
**Implementation Tool**: Use writing-plans skill to generate detailed implementation steps