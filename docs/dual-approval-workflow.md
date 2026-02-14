# Dual-Approval Workflow Design

## Overview

Access requests require approval from **two parties** before access is granted:
1. **System Owner** - The owner of the application being requested
2. **Manager** - The direct manager of the requesting user

Both must approve. If either rejects, the request is denied.

## Security Principles

- **Separation of Duties**: No single person can grant access
- **Least Privilege**: Access requires explicit approval from both business (manager) and technical (system owner) stakeholders
- **Audit Trail**: All approval/rejection actions are logged with timestamps and reasons
- **Non-repudiation**: Each approver's decision is recorded independently

## Data Model Changes

### 1. Update `access_requests` Table

Add columns to track dual approval state:

```sql
ALTER TABLE access_requests ADD COLUMN manager_status TEXT DEFAULT 'pending';
-- Values: 'pending', 'approved', 'rejected'

ALTER TABLE access_requests ADD COLUMN manager_reviewed_by TEXT;
ALTER TABLE access_requests ADD COLUMN manager_reviewed_at TIMESTAMP;
ALTER TABLE access_requests ADD COLUMN manager_notes TEXT;

ALTER TABLE access_requests ADD COLUMN owner_status TEXT DEFAULT 'pending';
-- Values: 'pending', 'approved', 'rejected'

ALTER TABLE access_requests ADD COLUMN owner_reviewed_by TEXT;
ALTER TABLE access_requests ADD COLUMN owner_reviewed_at TIMESTAMP;
ALTER TABLE access_requests ADD COLUMN owner_notes TEXT;

ALTER TABLE access_requests ADD COLUMN rejection_message TEXT;
-- Message shown to user if rejected
```

### 2. Update `applications` Table

Ensure every application has an owner:

```sql
-- owner_id already exists, but make it required for approval workflow
-- Applications without owners fall back to admin-only approval
```

## Status Logic

The overall `status` field is computed from the two approval states:

| Manager Status | Owner Status | Overall Status |
|---------------|--------------|----------------|
| pending       | pending      | pending        |
| pending       | approved     | pending        |
| approved      | pending      | pending        |
| **approved**  | **approved** | **approved**   |
| rejected      | *            | rejected       |
| *             | rejected     | rejected       |

## API Changes

### 1. GET `/api/v1/access-requests/pending-approvals`

Update to return requests where:
- Current user is the **manager** of requester AND `manager_status = 'pending'`
- OR current user is the **system owner** of the application AND `owner_status = 'pending'`

Response includes `approval_type` field: `"manager"` or `"owner"`

### 2. POST `/api/v1/access-requests/{id}/review`

Update request body:
```json
{
  "action": "approve" | "reject",
  "notes": "Optional notes",
  "rejection_message": "Message to show user (required if rejecting)"
}
```

Logic:
1. Determine if reviewer is manager or owner (or both)
2. Update the appropriate status field(s)
3. If both approved → set overall status to `approved`, grant role
4. If either rejected → set overall status to `rejected`, store rejection message
5. Create audit log entry

### 3. GET `/api/v1/access-requests/me`

Include `rejection_message` in response for rejected requests so users can see why.

## Validation Rules

1. **Self-approval prevention**:
   - Requester cannot be their own manager
   - Requester cannot be the system owner (for that request)

2. **Manager requirement**:
   - If user has no manager, only system owner approval needed
   - Admin can override and approve on behalf of missing manager

3. **Owner requirement**:
   - If application has no owner, only manager approval needed
   - Admin can override and approve on behalf of missing owner

4. **Both missing**:
   - If both manager and owner are missing, admin-only approval

## UI Changes

### 1. Pending Approvals Page

Show approval type badge:
- 🔵 "Manager Approval" - You are the requester's manager
- 🟠 "System Owner Approval" - You are the application owner

Show current approval state:
- "Awaiting manager approval" / "Manager approved ✓"
- "Awaiting owner approval" / "Owner approved ✓"

### 2. My Requests Page

For pending requests, show:
- Manager approval status with name
- Owner approval status with name

For rejected requests, show:
- `rejection_message` prominently
- Who rejected and when

### 3. Request Detail View

Timeline showing:
1. Request created
2. Manager reviewed (approved/rejected) - timestamp, notes
3. Owner reviewed (approved/rejected) - timestamp, notes
4. Access granted / Request rejected

## Notification Considerations (Future)

- Email system owner when new request for their application
- Email manager when direct report requests access
- Email requester when request is approved or rejected

## Migration Strategy

1. Add new columns with defaults
2. Existing `pending` requests: Set both `manager_status` and `owner_status` to `pending`
3. Existing `approved` requests: Set both to `approved`, copy `reviewed_by` to both fields
4. Existing `rejected` requests: Set manager to `rejected` (legacy behavior was manager-only)

## Implementation Order

1. **Database migration** - Add new columns
2. **Model updates** - Update AccessRequest struct
3. **Repository updates** - Update queries for pending approvals
4. **Handler updates** - Dual approval logic in Review endpoint
5. **Frontend - Pending Approvals** - Show approval type, current state
6. **Frontend - My Requests** - Show dual approval progress, rejection message
7. **Testing** - All approval combinations
8. **Audit logging** - Ensure all actions logged

## Edge Cases

| Scenario | Behavior |
|----------|----------|
| User is both manager and owner | Single approval from them satisfies both |
| Owner reviews before manager | Owner status updated, waits for manager |
| Request cancelled after partial approval | Both statuses reset, audit logged |
| Owner changed after request submitted | Original owner at time of request is approver |
| Manager changed after request submitted | New manager can approve (current manager relationship) |

## Security Checklist

- [ ] Verify reviewer is authorized (manager or owner) before allowing review
- [ ] Prevent self-approval in all cases
- [ ] Audit log every approval/rejection action
- [ ] Validate rejection_message is provided when rejecting
- [ ] Ensure status transitions are valid (can't approve already-rejected)
- [ ] Rate limit review endpoint to prevent abuse
