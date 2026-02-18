# Workspace Frontend Pages Design

## Overview

Wire existing workspace components into admin-only pages with API client methods. The backend has 55+ live endpoints for groups, org-units, and sync. Frontend components and TypeScript types exist but have no pages or API client wiring.

## Approach: Three Separate Admin Pages

### Pages

1. **`/admin/workspace/groups`** — Browse and inspect Google Workspace groups
   - Uses existing `GroupList` (includes `GroupCard` + `GroupFilters`)
   - Adds member detail view (dialog or expandable section) showing group members
   - Fetches from `GET /api/v1/workspace/groups` and `GET /api/v1/workspace/groups/{id}/members`

2. **`/admin/workspace/org-units`** — Visualize organizational structure
   - Uses existing `OrgUnitList` (includes `OrgUnitTree` + `OrgUnitCard` + `OrgUnitFilters`)
   - Tree view for hierarchy, card view for flat browsing
   - Fetches from `GET /api/v1/workspace/org-units`

3. **`/admin/workspace/sync`** — Monitor and trigger workspace sync operations
   - Uses existing `SyncStatusIndicator` for live status
   - Adds sync history table (paginated list of past sync operations)
   - Manual trigger buttons for full sync, groups-only, org-units-only
   - Fetches from `GET /api/v1/workspace/sync/status` and `POST /api/v1/workspace/sync`

### API Client Additions (`src/lib/api.ts`)

```typescript
// Groups
getWorkspaceGroups(): WorkspaceGroup[]
getWorkspaceGroup(id: string): WorkspaceGroup
getGroupMembers(groupId: string): WorkspaceGroupMember[]

// Org Units
getWorkspaceOrgUnits(): WorkspaceOrgUnit[]
getWorkspaceOrgUnit(id: string): WorkspaceOrgUnit

// Sync
getWorkspaceSyncStatus(): WorkspaceSyncResponse
triggerWorkspaceSync(type: WorkspaceSyncType): WorkspaceSyncStatusItem

// User groups (for cross-reference)
getUserGroups(userId: string): WorkspaceGroup[]
```

### Sidebar Changes (`src/components/sidebar.tsx`)

Add under Admin section:
- Workspace Groups (`/admin/workspace/groups`) — icon: Users
- Org Structure (`/admin/workspace/org-units`) — icon: Network
- Sync Status (`/admin/workspace/sync`) — icon: RefreshCw

### Visibility

Admin-only. All three pages require admin access, consistent with other `/admin/*` routes.

### What Already Exists

| Layer | Status |
|-------|--------|
| Backend endpoints | Live (55+ routes) |
| TypeScript types | Complete (`WorkspaceGroup`, `WorkspaceOrgUnit`, `WorkspaceSyncStatusItem`, etc.) |
| Presentation components | Complete (GroupList, GroupCard, GroupFilters, OrgUnitList, OrgUnitTree, OrgUnitCard, OrgUnitFilters, SyncStatusIndicator) |
| API client methods | Missing |
| Pages | Missing |
| Sidebar nav items | Missing |

### No New Components Needed

Existing workspace components handle presentation, filtering, view toggling, and loading states. Pages fetch data via API client and pass as props.

### Patterns to Follow

- `"use client"` directive on all pages
- Wrap in `<ProtectedLayout>`
- `useState`/`useEffect` for data fetching
- Skeleton loaders during fetch
- Error states with retry
- shadcn/ui components (Card, Table, Button, Badge, Dialog)
