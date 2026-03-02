# Revocation Monitoring Dashboard — Design

## Overview

Admin-only dashboard at `/admin/revocations` providing both operational monitoring and historical investigation of the NATS JetStream revocation pipeline. View-only for the initial release.

## Data Layer: Audit Logs Only

All revocation data already exists in the `audit_logs` table via four action types:
- `revocation.queued` — event published to NATS
- `revocation.completed` — user successfully removed from Google group
- `revocation.failed` — all 3 retry attempts exhausted
- `revocation.skipped` — user has other active roles in the application

The `details` JSON field contains structured metadata: `user_email`, `application_id`, `role_id`, `error`, `attempts`, `google_group_email`. No new database tables or migrations are needed.

NATS connection health is checked via `js.AccountInfo()` on the existing JetStream connection.

## Backend API

Three admin-only endpoints under `/api/v1/admin/revocations/`:

### `GET /summary`

Aggregated counts from audit logs plus NATS health:

```json
{
  "total_queued": 142,
  "total_completed": 135,
  "total_failed": 4,
  "total_skipped": 38,
  "failed_last_24h": 2,
  "completed_last_24h": 8,
  "nats_connected": true
}
```

Single query: `SELECT action, COUNT(*) FROM audit_logs WHERE action LIKE 'revocation.%' GROUP BY action` plus a 24h-filtered variant.

### `GET /events?status=failed&user_email=&start_date=&end_date=&page=1&per_page=20`

Paginated revocation audit log entries with parsed metadata:

```json
{
  "events": [{
    "id": "uuid",
    "action": "revocation.failed",
    "user_email": "john@example.com",
    "application_id": "uuid",
    "role_id": "uuid",
    "error": "Google API 503",
    "attempts": 3,
    "created_at": "2026-03-01T..."
  }],
  "total": 4,
  "page": 1,
  "per_page": 20
}
```

Filters: `status` (maps to `revocation.<status>` action), `user_email`, date range.

### `GET /events/:id`

Single event with full detail (raw audit log entry with all parsed metadata).

## Frontend Page

### Route & Navigation

- Page: `frontend/src/app/admin/revocations/page.tsx`
- Sidebar: "Revocations" entry with `ShieldAlert` icon, between "Integration Sync" and "Group Scripts"

### Layout (top to bottom)

1. **Header** — "Revocation Monitoring" with NATS connection indicator (green/red dot)

2. **Summary Cards** — `grid-cols-2 lg:grid-cols-4`:
   - Completed (green) — total + last 24h
   - Failed (red) — total + last 24h
   - Queued (blue) — total count
   - Skipped (slate) — total count

3. **Filter Bar** — status dropdown, user email input, date range pickers, Apply/Clear buttons

4. **Events Table** — columns: Status (badge), User, Application, Role, Error (failed only), Timestamp. Paginated.

5. **Auto-refresh** — 30-second polling interval

### Status Badge Colors

| Status | Badge Color |
|--------|------------|
| completed | green |
| failed | red |
| queued | blue |
| skipped | slate |

## Files to Create/Modify

### Backend (create)
- `backend/internal/handlers/revocation_handler.go` — HTTP handler
- `backend/internal/services/revocation_monitor_service.go` — query + JSON parsing logic

### Backend (modify)
- `backend/cmd/server/main.go` — wire handler, register routes

### Frontend (create)
- `frontend/src/app/admin/revocations/page.tsx` — dashboard page

### Frontend (modify)
- `frontend/src/lib/api.ts` — add API functions
- `frontend/src/lib/types.ts` — add response types
- `frontend/src/components/sidebar.tsx` — add nav item

## Not In Scope

- Retry/resolve actions (view-only)
- WebSocket/SSE real-time updates (polling is sufficient)
- Dedicated `revocation_events` database table
- Click-to-expand row detail view
