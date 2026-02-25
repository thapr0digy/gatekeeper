# Audit Log Enhancements Design

## Overview

Enhance the audit log system with filtering by action/resource/date/user and server-side CSV export. Both admins and regular users get the full enhanced UI, scoped to their access level.

## Current State

- **Backend repository** already supports filtering via `AuditLogFilter` (action, resource_type, user_id, start_date, end_date)
- **Backend handler** ignores all filters — only paginates
- **Frontend** shows a plain paginated table with no filtering or export

## Changes

### Backend: Handler Filter Params

Update `GET /api/v1/audit-logs` to parse query params and pass them to the existing `List()` repository method:

| Query Param     | Type    | Example                    | Notes                              |
|-----------------|---------|----------------------------|------------------------------------|
| `action`        | string  | `access_request.create`    | Matches AuditAction enum           |
| `resource_type` | string  | `application`              | Matches ResourceType enum          |
| `start_date`    | RFC3339 | `2026-01-01T00:00:00Z`     | Inclusive >=                        |
| `end_date`      | RFC3339 | `2026-02-25T23:59:59Z`     | Inclusive <=                        |
| `user_id`       | UUID    | `9f795b9c-...`             | Admin-only; forced for regular users |

Regular users always have `user_id` forced to their own ID (existing behavior preserved).

### Backend: CSV Export Endpoint

New route: `GET /api/v1/audit-logs/export`

- Same filter query params as list endpoint
- Same access control: admins export all, users export own
- No pagination — streams all matching results
- `Content-Type: text/csv`, `Content-Disposition: attachment; filename="audit-logs-YYYY-MM-DD.csv"`
- Safety limit: 10,000 rows max
- CSV columns: `Timestamp, User Email, Action, Resource Type, Resource ID, IP Address, Metadata`
- Metadata flattened to JSON string in CSV cell
- Uses Go `encoding/csv` — no temp files, no new dependencies

### Frontend: Filter Bar

Horizontal filter bar above the audit log table using existing Shadcn components:

- **Action type** — Select dropdown with 23 predefined actions, "All Actions" default
- **Resource type** — Select dropdown with 8 resource types, "All Resources" default
- **Date range** — Two date inputs (Start / End)
- **User filter** — Select dropdown of users, admin-only
- **Apply / Clear** — Apply fetches page 1 with filters, Clear resets

Pagination resets when filters change.

### Frontend: Export Button

- "Export CSV" button right-aligned in filter bar
- Fetches `/api/v1/audit-logs/export` with active filters
- Downloads via blob URL
- Loading spinner during download
- Disabled on empty state

### API Client Updates

Update `getAuditLogs()` to accept optional `AuditLogFilters` object:

```typescript
interface AuditLogFilters {
  action?: string;
  resource_type?: string;
  start_date?: string;
  end_date?: string;
  user_id?: string;
}
```

Add `exportAuditLogs(filters)` returning a Blob.

## Non-Goals

- No new database migrations
- No new dependencies
- No aggregation/analytics/charts
- No real-time streaming
- No PDF or JSON export formats
