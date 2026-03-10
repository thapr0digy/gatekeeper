# Design: GitHub Drift Detection

## Problem

GitHub team memberships can be changed directly (outside Gatekeeper), creating drift between the authoritative Google Workspace groups and actual GitHub state. There's no visibility into these unauthorized changes.

## Solution

Scheduled scan that compares GitHub team memberships against their mapped Google Workspace groups. Drift is flagged for admin resolution via a dedicated dashboard.

## Architecture

### Detection Flow

```
Scheduled scan (every 30 min, configurable)
    → For each ApplicationGroupMapping (role → Google group → GitHub team):
        → Local DB: Google group members (workspace_group_members)
        → GitHub API: team members (existing GitHub client)
        → Diff:
            - Extra in GitHub = unauthorized_access
            - Missing in GitHub = missing_access
        → Persist as drift_events (skip duplicates for open events)
```

### Remediation Flow

```
Admin views /admin/drift
    → Sees unresolved drift events
    → Per event, chooses action:
        - "Remove from GitHub" → calls GitHub API to remove team member
        - "Add to Google Group" → adds user to Google Workspace group
        - "Ignore" → marks as ignored with reason
    → Action executed, audit logged
```

## Components

### DriftDetectionService (backend)

- Runs as background job (every 30 min, configurable via `DRIFT_SCAN_INTERVAL`)
- Uses existing GitHub client (`pkg/github/`) for team membership queries
- Reads Google group members from local `workspace_group_members` table (already synced)
- Deduplicates: skips creating events for user+team combos that already have an open event
- Manual scan trigger via API

### Database

New `drift_events` table:

```sql
CREATE TABLE drift_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL DEFAULT 'github',
    drift_type VARCHAR(50) NOT NULL,            -- 'unauthorized_access', 'missing_access'
    external_user VARCHAR(255) NOT NULL,         -- GitHub username
    external_resource VARCHAR(255) NOT NULL,     -- GitHub team slug
    google_group_email VARCHAR(255),             -- Mapped Google group
    role_id UUID REFERENCES roles(id),
    application_id UUID REFERENCES applications(id),
    detected_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    remediation_status VARCHAR(50) DEFAULT 'pending',  -- 'pending', 'removed', 'approved', 'ignored'
    remediation_action VARCHAR(50),              -- 'remove_from_github', 'add_to_google_group', 'ignore'
    remediated_at TIMESTAMP,
    remediated_by UUID REFERENCES users(id),
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_drift_events_status ON drift_events(remediation_status);
CREATE INDEX idx_drift_events_provider ON drift_events(provider);
CREATE INDEX idx_drift_events_detected_at ON drift_events(detected_at);
CREATE INDEX idx_drift_events_external_user_resource ON drift_events(external_user, external_resource, remediation_status);
```

### API Endpoints

```
GET  /api/v1/admin/drift           — list drift events (filterable by status, date)
GET  /api/v1/admin/drift/summary   — counts by status, last scan time
POST /api/v1/admin/drift/{id}/remediate — execute action (remove/approve/ignore)
POST /api/v1/admin/drift/scan      — trigger manual scan
```

### Frontend (`/admin/drift`)

- Summary cards: unresolved count, last scan time, total detected
- Filterable event table with action buttons per row
- Confirmation dialogs for remediation actions
- Admin-only (same pattern as `/admin/revocations`)

## Scope Boundaries

**In scope:**
- GitHub team membership drift detection
- Google Workspace group as source of truth
- Admin dashboard with remediation actions
- Audit logging for all actions

**Out of scope (can add later):**
- Webhook-based real-time detection
- Auto-remediation
- DigitalOcean/GCP drift detection
- Slack/email alerts

## Key Decisions

1. **Scheduled scan over webhooks** — simpler, catches all drift (not just new), no public endpoint needed, Google group data already local
2. **Admin action over auto-remediate** — avoids removing legitimate access (contractors, bot accounts); can add auto-remediation as opt-in later
3. **Dedicated page over extending existing pages** — drift is a distinct concept from revocations or sync status
4. **GitHub client reuse** — existing `pkg/github/` client with configured PAT, no new auth setup
