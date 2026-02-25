# Expiration → Revocation Design

## Overview

Wire the existing expiration service to actually revoke access when time-bound roles expire. Uses an event-driven architecture with a separate revocation worker processing a task queue.

## Revocation Behavior

Two scenarios based on prior access:

1. **New application access** — User had no prior role in the app. On expiration: deactivate the granted role AND remove them from the associated Google Group.
2. **Role change within same app** — User already had Role A, requested Role B (both kept active during overlap). On expiration of Role B: deactivate Role B only. Role A was never touched, so access naturally reverts.

**Detection:** At expiration time, query for other active roles in the same application. No schema changes or approval-time tagging needed.

## Data Model

### New Table: `revocation_tasks`

```sql
CREATE TABLE revocation_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    role_id UUID NOT NULL REFERENCES roles(id),
    application_id UUID NOT NULL REFERENCES applications(id),
    action VARCHAR(20) NOT NULL,              -- 'remove_group'
    google_group_email VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending, processing, completed, failed
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 3,
    last_error TEXT,
    next_retry_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE INDEX idx_revocation_tasks_status ON revocation_tasks(status);
CREATE INDEX idx_revocation_tasks_next_retry ON revocation_tasks(next_retry_at);
```

### Index Addition

```sql
CREATE INDEX idx_user_roles_expires_at ON user_roles(expires_at) WHERE is_active = true AND expires_at IS NOT NULL;
```

No changes to existing tables.

## Component Design

### 1. Expiration Service (Modified)

**Fix `GetExpired()`** — replace the empty stub with a real query for active roles where `expires_at <= now()`.

**Modified `processExpiredRole()` flow:**
1. Deactivate the expired role (`is_active = false`)
2. Create audit log (`role.expired`)
3. Check if user has other active roles in this application
4. If no other roles → create a `revocation_task` with action `remove_group`
5. If other roles exist → create audit log (`revocation.skipped`)

### 2. Revocation Worker (New)

Background service running every 30 seconds. Picks up tasks where:
- `status = 'pending'`, OR
- `status = 'failed'` AND `next_retry_at <= now()` AND `attempts < max_attempts`

**Processing a task:**
1. Set status to `processing`
2. Look up `ApplicationGroupMapping` for the app+role to get Google Group email
3. Call Google Admin SDK to remove user from group
4. On success: set `completed`, update `provisioning_status` to `revoked`, audit log `revocation.completed`
5. On failure: increment `attempts`, set `next_retry_at` with exponential backoff (1min, 5min, 25min), set status `failed`
6. If `attempts >= max_attempts`: permanent `failed`, audit log `revocation.failed`

Uses `SELECT ... FOR UPDATE SKIP LOCKED` for safe concurrent processing.

### 3. Google Admin Group Service (New)

Real implementation of `TerraformGroupService` interface using Google Admin SDK.

- `RemoveUserFromGroup()` → `admin.Members.Delete(groupEmail, userEmail)`
- `AddUserToGroup()` → `admin.Members.Insert(groupEmail, member)`

**Error classification:**
- **Retryable:** network errors, 5xx, rate limit (429)
- **Permanent:** 404 (member not found — treat as success), 403 (insufficient permissions — alert admin)

**Configuration:** `GOOGLE_GROUP_AUTO_REVOKE=true` controls whether the real service is used.

### 4. Audit Trail

New audit actions:
- `revocation.queued` — task created
- `revocation.completed` — user removed from Google Group
- `revocation.failed` — all retries exhausted
- `revocation.skipped` — user has other active roles, no removal needed

Metadata: user email, group email, application name, attempt count, error message.

No new UI — existing audit log page with filtering covers admin visibility.

## Architecture Diagram

```
Expiration Service (5min)         Revocation Worker (30s)
┌──────────────────────┐         ┌──────────────────────────┐
│ GetExpired() query   │         │ Poll revocation_tasks    │
│ Deactivate role      │         │ where pending/retryable  │
│ Check other roles    │         │                          │
│ Enqueue task ────────┼────────>│ Google Admin SDK call    │
│                      │         │ Retry with backoff       │
└──────────────────────┘         │ Update status + audit    │
                                 └──────────────────────────┘
                                           │
                                           ▼
                                 Google Workspace API
                                 (Members.Delete)
```
