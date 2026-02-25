# Audit Log Enhancements Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add filtering (action, resource type, date range, user) and server-side CSV export to the audit log system.

**Architecture:** Wire existing `AuditLogFilter` repository through the handler as query params, add a new CSV export endpoint, and build a filter bar in the frontend using existing Shadcn components. No new migrations or dependencies.

**Tech Stack:** Go (net/http, encoding/csv), Next.js/TypeScript, Shadcn UI (Select, Input, Button)

---

### Task 1: Backend — Wire Filter Params Into List Handler

**Files:**
- Modify: `backend/internal/handlers/audit_logs.go`

**Step 1: Add imports for `time` and `models`**

Add `"time"` and `"github.com/yourorg/gatekeeper/internal/models"` to the import block.

**Step 2: Parse filter query params in the `List` method**

After the pagination parsing (lines 33-43), before the filter construction (line 45), add query param parsing:

```go
	// Parse filter params
	actionParam := query.Get("action")
	resourceTypeParam := query.Get("resource_type")
	startDateParam := query.Get("start_date")
	endDateParam := query.Get("end_date")
	userIDParam := query.Get("user_id")
```

**Step 3: Build the filter struct with all params**

Replace the existing filter construction (lines 45-52) with:

```go
	filter := &repositories.AuditLogFilter{}

	// Non-admins can only see their own logs
	if !middleware.IsAdmin(r.Context()) {
		filter.UserID = &userID
	} else if userIDParam != "" {
		filter.UserID = &userIDParam
	}

	if actionParam != "" {
		filter.Action = models.AuditAction(actionParam)
	}
	if resourceTypeParam != "" {
		filter.ResourceType = models.ResourceType(resourceTypeParam)
	}
	if startDateParam != "" {
		if t, err := time.Parse(time.RFC3339, startDateParam); err == nil {
			filter.StartDate = &t
		}
	}
	if endDateParam != "" {
		if t, err := time.Parse(time.RFC3339, endDateParam); err == nil {
			filter.EndDate = &t
		}
	}
```

**Step 4: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Build succeeds with no errors.

**Step 5: Commit**

```bash
git add backend/internal/handlers/audit_logs.go
git commit -m "feat: wire filter query params into audit log list handler"
```

---

### Task 2: Backend — Add CSV Export Endpoint

**Files:**
- Modify: `backend/internal/handlers/audit_logs.go`
- Modify: `backend/cmd/server/main.go` (register route)

**Step 1: Add `encoding/csv`, `encoding/json`, and `fmt` to imports**

In `audit_logs.go`, add `"encoding/csv"`, `"encoding/json"`, and `"fmt"` to the import block.

**Step 2: Add the `Export` method to `AuditLogHandler`**

Add after the `List` method:

```go
const maxExportRows = 10000

// Export handles GET /api/v1/audit-logs/export.
// Streams all matching audit logs as a CSV file.
func (h *AuditLogHandler) Export(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	query := r.URL.Query()

	filter := &repositories.AuditLogFilter{}

	if !middleware.IsAdmin(r.Context()) {
		filter.UserID = &userID
	} else if uid := query.Get("user_id"); uid != "" {
		filter.UserID = &uid
	}

	if v := query.Get("action"); v != "" {
		filter.Action = models.AuditAction(v)
	}
	if v := query.Get("resource_type"); v != "" {
		filter.ResourceType = models.ResourceType(v)
	}
	if v := query.Get("start_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.StartDate = &t
		}
	}
	if v := query.Get("end_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.EndDate = &t
		}
	}

	logs, _, err := h.auditLogRepo.List(r.Context(), filter, maxExportRows, 0)
	if err != nil {
		response.InternalServerError(w, "failed to export audit logs")
		return
	}

	filename := fmt.Sprintf("audit-logs-%s.csv", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	writer.Write([]string{"Timestamp", "User Email", "Action", "Resource Type", "Resource ID", "IP Address", "Metadata"})

	for _, log := range logs {
		email := ""
		if log.User != nil {
			email = log.User.Email
		}
		resourceID := ""
		if log.ResourceID != nil {
			resourceID = *log.ResourceID
		}
		metadata := ""
		if log.Metadata != nil {
			metadata = string(log.Metadata)
		}

		writer.Write([]string{
			log.CreatedAt.Format(time.RFC3339),
			email,
			string(log.Action),
			string(log.ResourceType),
			resourceID,
			log.IPAddress,
			metadata,
		})
	}
}
```

**Step 3: Extract shared filter parsing into a helper**

To keep DRY, extract a `parseAuditLogFilter` method on `AuditLogHandler` and use it in both `List` and `Export`. Add this method:

```go
func (h *AuditLogHandler) parseFilter(r *http.Request, userID string, isAdmin bool) *repositories.AuditLogFilter {
	query := r.URL.Query()
	filter := &repositories.AuditLogFilter{}

	if !isAdmin {
		filter.UserID = &userID
	} else if uid := query.Get("user_id"); uid != "" {
		filter.UserID = &uid
	}

	if v := query.Get("action"); v != "" {
		filter.Action = models.AuditAction(v)
	}
	if v := query.Get("resource_type"); v != "" {
		filter.ResourceType = models.ResourceType(v)
	}
	if v := query.Get("start_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.StartDate = &t
		}
	}
	if v := query.Get("end_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.EndDate = &t
		}
	}

	return filter
}
```

Then refactor `List` and `Export` to both call `h.parseFilter(r, userID, middleware.IsAdmin(r.Context()))`.

**Step 4: Register the export route in `main.go`**

In `backend/cmd/server/main.go`, find line 398 (the existing audit-logs route) and add the export route right after:

```go
	mux.Handle("GET /api/v1/audit-logs", authMiddleware.ThenFunc(auditLogHandler.List))
	mux.Handle("GET /api/v1/audit-logs/export", authMiddleware.ThenFunc(auditLogHandler.Export))
```

**Step 5: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Build succeeds with no errors.

**Step 6: Commit**

```bash
git add backend/internal/handlers/audit_logs.go backend/cmd/server/main.go
git commit -m "feat: add server-side CSV export endpoint for audit logs"
```

---

### Task 3: Backend — Manual Verification

**Step 1: Restart the backend server**

Kill the running backend and restart:
```bash
cd backend && go run ./cmd/server
```

**Step 2: Test filtered list endpoint**

```bash
curl -s 'http://localhost:8080/api/v1/audit-logs?action=access_request.create&page=1&per_page=5' \
  -H 'Cookie: <auth-cookie>' | jq '.meta'
```

Expected: Returns filtered results (or empty if no matching logs). No errors.

**Step 3: Test export endpoint**

```bash
curl -s 'http://localhost:8080/api/v1/audit-logs/export' \
  -H 'Cookie: <auth-cookie>' -D -
```

Expected: Response headers include `Content-Type: text/csv` and `Content-Disposition: attachment`. Body is valid CSV.

**Step 4: Commit (no changes — verification only)**

No commit needed for this task.

---

### Task 4: Frontend — Update API Client with Filter Support

**Files:**
- Modify: `frontend/src/lib/types.ts`
- Modify: `frontend/src/lib/api.ts`

**Step 1: Add `AuditLogFilters` interface to types**

In `frontend/src/lib/types.ts`, add near the `AuditLog` interface:

```typescript
export interface AuditLogFilters {
  action?: string;
  resource_type?: string;
  start_date?: string;
  end_date?: string;
  user_id?: string;
}
```

**Step 2: Update `getAuditLogs` to accept filters**

In `frontend/src/lib/api.ts`, modify `getAuditLogs` to accept a filters parameter and build the query string from it:

```typescript
export async function getAuditLogs(
  page = 1,
  perPage = 50,
  filters?: AuditLogFilters
): Promise<ApiResponse<PaginatedResponse<AuditLog>>> {
```

Build the URL with filter params:

```typescript
  const params = new URLSearchParams({
    page: String(page),
    per_page: String(perPage),
  });
  if (filters?.action) params.set("action", filters.action);
  if (filters?.resource_type) params.set("resource_type", filters.resource_type);
  if (filters?.start_date) params.set("start_date", filters.start_date);
  if (filters?.end_date) params.set("end_date", filters.end_date);
  if (filters?.user_id) params.set("user_id", filters.user_id);

  const url = `/api/v1/audit-logs?${params.toString()}`;
```

Replace the hard-coded URL string with `url` in both the initial fetch and the retry fetch.

Import `AuditLogFilters` from `"./types"` in the import block at the top of `api.ts`.

**Step 3: Add `exportAuditLogs` function**

Add after the updated `getAuditLogs`:

```typescript
export async function exportAuditLogs(
  filters?: AuditLogFilters
): Promise<Blob | null> {
  const params = new URLSearchParams();
  if (filters?.action) params.set("action", filters.action);
  if (filters?.resource_type) params.set("resource_type", filters.resource_type);
  if (filters?.start_date) params.set("start_date", filters.start_date);
  if (filters?.end_date) params.set("end_date", filters.end_date);
  if (filters?.user_id) params.set("user_id", filters.user_id);

  try {
    const response = await fetch(
      `/api/v1/audit-logs/export?${params.toString()}`,
      { credentials: "include" }
    );

    if (response.status === 401) {
      const refreshResp = await fetch("/api/v1/auth/refresh", {
        method: "POST",
        credentials: "include",
      });
      if (refreshResp.ok) {
        const retryResponse = await fetch(
          `/api/v1/audit-logs/export?${params.toString()}`,
          { credentials: "include" }
        );
        if (retryResponse.ok) return retryResponse.blob();
      }
      return null;
    }

    if (!response.ok) return null;
    return response.blob();
  } catch {
    return null;
  }
}
```

**Step 4: Verify build**

Run: `cd frontend && bun run build`
Expected: Build succeeds. (The page still calls `getAuditLogs(page, 10)` which is backwards compatible.)

**Step 5: Commit**

```bash
git add frontend/src/lib/types.ts frontend/src/lib/api.ts
git commit -m "feat: add filter and export support to audit log API client"
```

---

### Task 5: Frontend — Build Filter Bar and Export Button

**Files:**
- Modify: `frontend/src/app/audit/page.tsx`

**Step 1: Add imports**

Add to the existing imports:

```typescript
import { getAuditLogs, getUsers, exportAuditLogs } from "@/lib/api";
import { AuditLog, AuditLogFilters, PaginatedResponse, User } from "@/lib/types";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Download, Loader2 } from "lucide-react";
```

**Step 2: Add constants for filter options**

Add above the `AuditPage` component:

```typescript
const AUDIT_ACTIONS = [
  "user.login", "user.logout",
  "user.create", "user.update", "user.deactivate", "user.activate",
  "access_request.create", "access_request.cancel", "access_request.approve", "access_request.reject",
  "role.grant", "role.revoke", "role.expired",
  "application.create", "application.update", "application.delete",
  "github.access_revoke", "rippling.sync", "terraform.generate",
  "workspace.snapshot_created", "workspace.snapshot_cleanup",
  "workspace.rollback_initiated", "workspace.rollback_approved",
  "workspace.rollback_executed", "workspace.rollback_completed",
  "workspace.rollback_failed", "workspace.rollback_cancelled",
  "group.access_granted", "group.access_revoked",
  "group.access_expired", "group.provisioning_pending",
];

const RESOURCE_TYPES = [
  "user", "application", "role", "access_request",
  "workspace_snapshot", "workspace_rollback", "system", "group_membership",
];
```

**Step 3: Add filter state and users state to `AuditPage`**

Inside the component, after existing state declarations:

```typescript
  const [filters, setFilters] = useState<AuditLogFilters>({});
  const [appliedFilters, setAppliedFilters] = useState<AuditLogFilters>({});
  const [users, setUsers] = useState<User[]>([]);
  const [exporting, setExporting] = useState(false);
```

**Step 4: Fetch users list for admin filter**

Add a `useEffect` to load users when admin:

```typescript
  useEffect(() => {
    if (currentUser?.is_admin) {
      getUsers(1, 100).then((res) => {
        if (res.data?.data) setUsers(res.data.data);
      });
    }
  }, [currentUser?.is_admin]);
```

**Step 5: Update the logs fetch to include filters**

Change the existing `fetchLogs` call from:
```typescript
const response = await getAuditLogs(page, 10);
```
to:
```typescript
const response = await getAuditLogs(page, 10, appliedFilters);
```

Add `appliedFilters` to the dependency array: `[page, appliedFilters]`.

**Step 6: Add filter handlers**

```typescript
  function handleApplyFilters() {
    setAppliedFilters({ ...filters });
    setPage(1);
  }

  function handleClearFilters() {
    setFilters({});
    setAppliedFilters({});
    setPage(1);
  }

  async function handleExport() {
    setExporting(true);
    try {
      const blob = await exportAuditLogs(appliedFilters);
      if (blob) {
        const url = URL.createObjectURL(blob);
        const a = document.createElement("a");
        a.href = url;
        a.download = `audit-logs-${new Date().toISOString().split("T")[0]}.csv`;
        a.click();
        URL.revokeObjectURL(url);
      }
    } finally {
      setExporting(false);
    }
  }
```

**Step 7: Add the filter bar JSX**

Insert between the page header `<div>` and the `<Card>`, inside the `space-y-6` div:

```tsx
        <Card>
          <CardContent className="p-4">
            <div className="flex flex-wrap items-end gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-slate-500">Action</label>
                <Select
                  value={filters.action || ""}
                  onValueChange={(v) =>
                    setFilters((f) => ({ ...f, action: v || undefined }))
                  }
                >
                  <SelectTrigger className="w-[200px]">
                    <SelectValue placeholder="All Actions" />
                  </SelectTrigger>
                  <SelectContent>
                    {AUDIT_ACTIONS.map((a) => (
                      <SelectItem key={a} value={a}>
                        {a}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1">
                <label className="text-xs font-medium text-slate-500">Resource Type</label>
                <Select
                  value={filters.resource_type || ""}
                  onValueChange={(v) =>
                    setFilters((f) => ({ ...f, resource_type: v || undefined }))
                  }
                >
                  <SelectTrigger className="w-[180px]">
                    <SelectValue placeholder="All Resources" />
                  </SelectTrigger>
                  <SelectContent>
                    {RESOURCE_TYPES.map((rt) => (
                      <SelectItem key={rt} value={rt}>
                        {rt}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1">
                <label className="text-xs font-medium text-slate-500">Start Date</label>
                <Input
                  type="date"
                  className="w-[160px]"
                  value={filters.start_date?.split("T")[0] || ""}
                  onChange={(e) =>
                    setFilters((f) => ({
                      ...f,
                      start_date: e.target.value
                        ? `${e.target.value}T00:00:00Z`
                        : undefined,
                    }))
                  }
                />
              </div>

              <div className="space-y-1">
                <label className="text-xs font-medium text-slate-500">End Date</label>
                <Input
                  type="date"
                  className="w-[160px]"
                  value={filters.end_date?.split("T")[0] || ""}
                  onChange={(e) =>
                    setFilters((f) => ({
                      ...f,
                      end_date: e.target.value
                        ? `${e.target.value}T23:59:59Z`
                        : undefined,
                    }))
                  }
                />
              </div>

              {currentUser?.is_admin && (
                <div className="space-y-1">
                  <label className="text-xs font-medium text-slate-500">User</label>
                  <Select
                    value={filters.user_id || ""}
                    onValueChange={(v) =>
                      setFilters((f) => ({ ...f, user_id: v || undefined }))
                    }
                  >
                    <SelectTrigger className="w-[220px]">
                      <SelectValue placeholder="All Users" />
                    </SelectTrigger>
                    <SelectContent>
                      {users.map((u) => (
                        <SelectItem key={u.id} value={u.id}>
                          {u.email}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              )}

              <div className="flex gap-2 ml-auto">
                <Button variant="outline" size="sm" onClick={handleClearFilters}>
                  Clear
                </Button>
                <Button size="sm" onClick={handleApplyFilters}>
                  Apply
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={handleExport}
                  disabled={exporting || (!logsData?.data?.length)}
                >
                  {exporting ? (
                    <Loader2 className="h-4 w-4 animate-spin mr-1" />
                  ) : (
                    <Download className="h-4 w-4 mr-1" />
                  )}
                  Export CSV
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
```

**Step 8: Verify build**

Run: `cd frontend && bun run build`
Expected: Build succeeds with no errors.

**Step 9: Commit**

```bash
git add frontend/src/app/audit/page.tsx
git commit -m "feat: add filter bar and CSV export button to audit log page"
```

---

### Task 6: Update Documentation

**Files:**
- Modify: `docs/api-endpoints.md`
- Modify: `CLAUDE.md`

**Step 1: Add export endpoint to API docs**

In `docs/api-endpoints.md`, find the audit logs section and add the export endpoint documentation:

```markdown
### Export Audit Logs
`GET /api/v1/audit-logs/export`

Returns all matching audit logs as a CSV file download.

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| action | string | Filter by action type (e.g., `access_request.create`) |
| resource_type | string | Filter by resource type (e.g., `application`) |
| start_date | RFC3339 | Filter logs from this date (inclusive) |
| end_date | RFC3339 | Filter logs until this date (inclusive) |
| user_id | UUID | Filter by user (admin-only) |

**Response:** CSV file with headers: Timestamp, User Email, Action, Resource Type, Resource ID, IP Address, Metadata

Max 10,000 rows per export.
```

Also update the existing list endpoint docs to document the same filter query params.

**Step 2: Update CLAUDE.md**

In the project root `CLAUDE.md`, move audit log enhancements from **Planned** to **Completed & Active**. Update the description to reflect what was built:

Change:
```
22. **Audit Log Enhancements**: Filtering by resource/action/date, export/download
```

To completed section entry:
```
22. **Audit Log Enhancements**: Filtering by action, resource type, date range, and user; server-side CSV export with 10k row limit
```

Remove it from the **Next Steps** section or mark it as done.

**Step 3: Commit**

```bash
git add docs/api-endpoints.md CLAUDE.md
git commit -m "docs: update API and project docs for audit log enhancements"
```
