# Workspace Frontend Pages Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Wire existing workspace components into three admin-only pages with API client methods and sidebar navigation.

**Architecture:** Three pages (`/admin/workspace/groups`, `/admin/workspace/org-units`, `/admin/workspace/sync`) each fetch data via new API client methods and pass it to existing presentation components. All pages are admin-only, following the existing `ProtectedLayout` + `useAuth` pattern.

**Tech Stack:** Next.js 16, TypeScript, shadcn/ui, lucide-react, Tailwind CSS, Bun runtime

---

### Task 1: Add Workspace API Client Methods

**Files:**
- Modify: `frontend/src/lib/api.ts`

**Step 1: Add workspace API methods to api.ts**

Add these imports at the top of `api.ts` (extend the existing import):

```typescript
import {
  User,
  Application,
  Role,
  AccessRequest,
  AuditLog,
  ApiResponse,
  PaginatedResponse,
  WorkspaceGroup,
  WorkspaceGroupMember,
  WorkspaceOrgUnit,
  WorkspaceSyncResponse,
  WorkspaceSyncStatusItem,
  WorkspaceSyncType,
} from "./types";
```

Add these functions at the end of `api.ts` (before the closing of the file):

```typescript
// Workspace: Groups
export async function getWorkspaceGroups(): Promise<ApiResponse<WorkspaceGroup[]>> {
  return fetchApi<WorkspaceGroup[]>("/v1/workspace/groups");
}

export async function getWorkspaceGroup(id: string): Promise<ApiResponse<WorkspaceGroup>> {
  return fetchApi<WorkspaceGroup>(`/v1/workspace/groups/${id}`);
}

export async function getGroupMembers(groupId: string): Promise<ApiResponse<WorkspaceGroupMember[]>> {
  return fetchApi<WorkspaceGroupMember[]>(`/v1/workspace/groups/${groupId}/members`);
}

// Workspace: Org Units
export async function getWorkspaceOrgUnits(): Promise<ApiResponse<WorkspaceOrgUnit[]>> {
  return fetchApi<WorkspaceOrgUnit[]>("/v1/workspace/org-units");
}

export async function getWorkspaceOrgUnit(id: string): Promise<ApiResponse<WorkspaceOrgUnit>> {
  return fetchApi<WorkspaceOrgUnit>(`/v1/workspace/org-units/${id}`);
}

// Workspace: Sync
export async function getWorkspaceSyncStatus(): Promise<ApiResponse<WorkspaceSyncResponse>> {
  return fetchApi<WorkspaceSyncResponse>("/v1/workspace/sync/status");
}

export async function triggerWorkspaceSync(syncType: WorkspaceSyncType): Promise<ApiResponse<WorkspaceSyncStatusItem>> {
  return fetchApi<WorkspaceSyncStatusItem>("/v1/workspace/sync", {
    method: "POST",
    body: JSON.stringify({ sync_type: syncType }),
  });
}

// Workspace: User groups
export async function getUserGroups(userId: string): Promise<ApiResponse<WorkspaceGroup[]>> {
  return fetchApi<WorkspaceGroup[]>(`/v1/users/${userId}/groups`);
}
```

**Step 2: Verify TypeScript compiles**

Run: `cd frontend && bunx tsc --noEmit 2>&1 | head -20`
Expected: No errors related to new API methods

**Step 3: Commit**

```bash
git add frontend/src/lib/api.ts
git commit -m "feat(frontend): add workspace API client methods"
```

---

### Task 2: Add Sidebar Navigation Items

**Files:**
- Modify: `frontend/src/components/sidebar.tsx`

**Step 1: Add workspace icons to the lucide-react import**

Update the import at line 5 to include `Network` and `RefreshCw`:

```typescript
import {
  Shield,
  LayoutDashboard,
  AppWindow,
  KeyRound,
  CheckCircle,
  Users,
  ScrollText,
  Terminal,
  Settings,
  PanelLeftClose,
  PanelLeftOpen,
  LogOut,
  Network,
  RefreshCw,
} from "lucide-react";
```

**Step 2: Add workspace nav items to adminNavItems array**

Replace the `adminNavItems` array (line 55-58) with:

```typescript
const adminNavItems: NavItem[] = [
  { label: "Workspace Groups", href: "/admin/workspace/groups", icon: Users },
  { label: "Org Structure", href: "/admin/workspace/org-units", icon: Network },
  { label: "Sync Status", href: "/admin/workspace/sync", icon: RefreshCw },
  { label: "Group Scripts", href: "/admin/group-scripts", icon: Terminal },
  { label: "Settings", href: "/admin/settings", icon: Settings },
];
```

**Step 3: Verify the dev server renders correctly**

Open: `http://localhost:3000` and check sidebar shows new items under Admin section.

**Step 4: Commit**

```bash
git add frontend/src/components/sidebar.tsx
git commit -m "feat(frontend): add workspace navigation items to admin sidebar"
```

---

### Task 3: Create Groups Page

**Files:**
- Create: `frontend/src/app/admin/workspace/groups/page.tsx`

**Step 1: Create the groups page**

```tsx
"use client";

import { useState, useEffect } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getWorkspaceGroups, getGroupMembers } from "@/lib/api";
import { GroupList } from "@/components/workspace";
import type { WorkspaceGroup, WorkspaceGroupMember } from "@/lib/types";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";

export default function WorkspaceGroupsPage() {
  const [groups, setGroups] = useState<WorkspaceGroup[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedGroup, setSelectedGroup] = useState<WorkspaceGroup | null>(null);
  const [members, setMembers] = useState<WorkspaceGroupMember[]>([]);
  const [membersLoading, setMembersLoading] = useState(false);

  useEffect(() => {
    async function load() {
      const resp = await getWorkspaceGroups();
      if (resp.error) {
        setError(resp.error);
      } else if (resp.data) {
        setGroups(resp.data);
      }
      setLoading(false);
    }
    load();
  }, []);

  async function handleGroupSelect(group: WorkspaceGroup) {
    setSelectedGroup(group);
    setMembersLoading(true);
    const resp = await getGroupMembers(group.id);
    if (resp.data) {
      setMembers(resp.data);
    }
    setMembersLoading(false);
  }

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Workspace Groups
          </h1>
          <p className="text-sm text-slate-500">
            Google Workspace groups synced from directory
          </p>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        <GroupList
          groups={groups}
          loading={loading}
          onGroupSelect={handleGroupSelect}
        />

        <Dialog open={!!selectedGroup} onOpenChange={() => setSelectedGroup(null)}>
          <DialogContent className="max-w-lg">
            <DialogHeader>
              <DialogTitle>{selectedGroup?.name}</DialogTitle>
              <p className="text-sm text-slate-500 font-mono">{selectedGroup?.email}</p>
            </DialogHeader>

            <div className="space-y-4">
              <div className="flex items-center gap-2 text-sm">
                <span className="text-slate-500">Type:</span>
                <Badge variant="secondary">{selectedGroup?.group_type}</Badge>
                <span className="text-slate-500 ml-2">Status:</span>
                <Badge variant={selectedGroup?.is_active ? "default" : "outline"}>
                  {selectedGroup?.is_active ? "Active" : "Inactive"}
                </Badge>
              </div>

              {selectedGroup?.description && (
                <p className="text-sm text-slate-600">{selectedGroup.description}</p>
              )}

              <div>
                <h3 className="text-sm font-medium text-slate-900 mb-2">
                  Members ({membersLoading ? "..." : members.length})
                </h3>
                {membersLoading ? (
                  <div className="space-y-2">
                    {[1, 2, 3].map((i) => (
                      <Skeleton key={i} className="h-8 w-full" />
                    ))}
                  </div>
                ) : members.length === 0 ? (
                  <p className="text-sm text-slate-400">No members found</p>
                ) : (
                  <div className="space-y-1 max-h-64 overflow-y-auto">
                    {members.map((m) => (
                      <div
                        key={m.id}
                        className="flex items-center justify-between py-1.5 px-2 rounded text-sm hover:bg-slate-50"
                      >
                        <span className="text-slate-700">
                          {m.user
                            ? `${m.user.first_name} ${m.user.last_name}`
                            : m.user_id}
                        </span>
                        <Badge variant="outline" className="text-xs">
                          {m.member_type}
                        </Badge>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </div>
          </DialogContent>
        </Dialog>
      </div>
    </ProtectedLayout>
  );
}
```

**Step 2: Verify the page renders**

Open: `http://localhost:3000/admin/workspace/groups`
Expected: Page loads with group list (may be empty if no workspace sync data exists). No console errors.

**Step 3: Commit**

```bash
git add frontend/src/app/admin/workspace/groups/page.tsx
git commit -m "feat(frontend): add workspace groups page"
```

---

### Task 4: Create Org Units Page

**Files:**
- Create: `frontend/src/app/admin/workspace/org-units/page.tsx`

**Step 1: Create the org units page**

```tsx
"use client";

import { useState, useEffect } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getWorkspaceOrgUnits } from "@/lib/api";
import { OrgUnitList } from "@/components/workspace";
import type { WorkspaceOrgUnit } from "@/lib/types";

export default function WorkspaceOrgUnitsPage() {
  const [orgUnits, setOrgUnits] = useState<WorkspaceOrgUnit[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function load() {
      const resp = await getWorkspaceOrgUnits();
      if (resp.error) {
        setError(resp.error);
      } else if (resp.data) {
        setOrgUnits(resp.data);
      }
      setLoading(false);
    }
    load();
  }, []);

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Organizational Structure
          </h1>
          <p className="text-sm text-slate-500">
            Google Workspace organizational units synced from directory
          </p>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        <OrgUnitList
          orgUnits={orgUnits}
          loading={loading}
        />
      </div>
    </ProtectedLayout>
  );
}
```

**Step 2: Verify the page renders**

Open: `http://localhost:3000/admin/workspace/org-units`
Expected: Page loads with org unit tree/card views. No console errors.

**Step 3: Commit**

```bash
git add frontend/src/app/admin/workspace/org-units/page.tsx
git commit -m "feat(frontend): add workspace org units page"
```

---

### Task 5: Create Sync Status Page

**Files:**
- Create: `frontend/src/app/admin/workspace/sync/page.tsx`

**Step 1: Create the sync page**

```tsx
"use client";

import { useState, useEffect, useCallback } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getWorkspaceSyncStatus, triggerWorkspaceSync } from "@/lib/api";
import { SyncStatusIndicator } from "@/components/workspace";
import type { WorkspaceSyncResponse, WorkspaceSyncType } from "@/lib/types";
import {
  Card,
  CardHeader,
  CardContent,
  CardTitle,
  CardDescription,
} from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";
import { RefreshCw } from "lucide-react";
import { formatDistanceToNow } from "date-fns";

const SYNC_TYPES: { type: WorkspaceSyncType; label: string; description: string }[] = [
  { type: "full_sync", label: "Full Sync", description: "Sync all groups, org units, and users" },
  { type: "groups_only", label: "Groups Only", description: "Sync Google Workspace groups" },
  { type: "org_units_only", label: "Org Units Only", description: "Sync organizational units" },
];

function statusColor(status: string): "default" | "secondary" | "destructive" | "outline" {
  switch (status) {
    case "completed": return "default";
    case "running": return "secondary";
    case "pending": return "outline";
    case "failed": return "destructive";
    default: return "outline";
  }
}

export default function WorkspaceSyncPage() {
  const [syncData, setSyncData] = useState<WorkspaceSyncResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [triggering, setTriggering] = useState<WorkspaceSyncType | null>(null);

  const loadSyncStatus = useCallback(async () => {
    const resp = await getWorkspaceSyncStatus();
    if (resp.error) {
      setError(resp.error);
    } else if (resp.data) {
      setSyncData(resp.data);
      setError(null);
    }
    setLoading(false);
  }, []);

  useEffect(() => {
    loadSyncStatus();
    const interval = setInterval(loadSyncStatus, 15000);
    return () => clearInterval(interval);
  }, [loadSyncStatus]);

  async function handleTriggerSync(syncType: WorkspaceSyncType) {
    setTriggering(syncType);
    const resp = await triggerWorkspaceSync(syncType);
    if (resp.error) {
      setError(resp.error);
    } else {
      await loadSyncStatus();
    }
    setTriggering(null);
  }

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
              Sync Status
            </h1>
            <p className="text-sm text-slate-500">
              Monitor and trigger Google Workspace sync operations
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={loadSyncStatus}>
            <RefreshCw className="h-4 w-4 mr-1" />
            Refresh
          </Button>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        {/* Live status indicator */}
        <SyncStatusIndicator refreshInterval={15000} />

        {/* Trigger sync actions */}
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Trigger Sync</CardTitle>
            <CardDescription>
              Manually trigger a workspace sync operation
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex flex-wrap gap-3">
              {SYNC_TYPES.map((st) => (
                <Button
                  key={st.type}
                  variant="outline"
                  disabled={triggering !== null}
                  onClick={() => handleTriggerSync(st.type)}
                >
                  {triggering === st.type && (
                    <RefreshCw className="h-4 w-4 mr-1 animate-spin" />
                  )}
                  {st.label}
                </Button>
              ))}
            </div>
          </CardContent>
        </Card>

        {/* Sync history */}
        {!loading && syncData && (
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">
                Sync History
                <Badge variant="secondary" className="ml-2">
                  {syncData.history_count}
                </Badge>
              </CardTitle>
              <CardDescription>Recent sync operations</CardDescription>
            </CardHeader>
            <CardContent>
              {syncData.recent_history.length === 0 ? (
                <p className="text-sm text-slate-400 py-4 text-center">
                  No sync history yet
                </p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Type</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Records</TableHead>
                      <TableHead>Started</TableHead>
                      <TableHead>Error</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {syncData.recent_history.map((item) => (
                      <TableRow key={item.id}>
                        <TableCell>
                          <Badge variant="outline">{item.sync_type}</Badge>
                        </TableCell>
                        <TableCell>
                          <Badge variant={statusColor(item.status)}>
                            {item.status}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-sm text-slate-600">
                          {item.processed_records}/{item.total_records}
                          {item.failed_records > 0 && (
                            <span className="text-red-500 ml-1">
                              ({item.failed_records} failed)
                            </span>
                          )}
                        </TableCell>
                        <TableCell className="text-sm text-slate-500">
                          {formatDistanceToNow(new Date(item.started_at), { addSuffix: true })}
                        </TableCell>
                        <TableCell className="text-sm text-red-500 max-w-xs truncate">
                          {item.error_message || "—"}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        )}
      </div>
    </ProtectedLayout>
  );
}
```

**Step 2: Verify the page renders**

Open: `http://localhost:3000/admin/workspace/sync`
Expected: Page loads with sync status indicator, trigger buttons, and history table. No console errors.

**Step 3: Commit**

```bash
git add frontend/src/app/admin/workspace/sync/page.tsx
git commit -m "feat(frontend): add workspace sync status page"
```

---

### Task 6: Final Verification

**Step 1: Verify all three pages load without errors**

- Open `http://localhost:3000/admin/workspace/groups` — groups page
- Open `http://localhost:3000/admin/workspace/org-units` — org units page
- Open `http://localhost:3000/admin/workspace/sync` — sync status page

**Step 2: Verify sidebar navigation**

- Log in as admin user
- Confirm "Workspace Groups", "Org Structure", "Sync Status" appear in admin section
- Click each nav item and verify it navigates to the correct page
- Verify active state highlights correctly

**Step 3: Verify TypeScript compilation**

Run: `cd frontend && bunx tsc --noEmit`
Expected: No errors

**Step 4: Final commit if any fixes needed**

```bash
git add -A
git commit -m "feat(frontend): wire workspace pages with API client and navigation"
```
