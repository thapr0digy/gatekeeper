"use client";

import { useEffect, useState } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { getAuditLogs, getUsers, exportAuditLogs } from "@/lib/api";
import { AuditLog, AuditLogFilters, PaginatedResponse, User } from "@/lib/types";
import { Card, CardContent } from "@/components/ui/card";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { Download, Loader2 } from "lucide-react";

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

function actionBadgeClassName(action: string): string {
  if (action.includes("create") || action.includes("approve")) {
    return "bg-green-100 text-green-800 border-transparent hover:bg-green-100";
  }
  if (
    action.includes("delete") ||
    action.includes("revoke") ||
    action.includes("cancel") ||
    action.includes("reject")
  ) {
    return "bg-red-100 text-red-800 border-transparent hover:bg-red-100";
  }
  return "bg-indigo-100 text-indigo-800 border-transparent hover:bg-indigo-100";
}

function LoadingSkeleton() {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Timestamp</TableHead>
          <TableHead>User</TableHead>
          <TableHead>Action</TableHead>
          <TableHead>Resource</TableHead>
          <TableHead>Details</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {Array.from({ length: 5 }).map((_, i) => (
          <TableRow key={i}>
            <TableCell>
              <Skeleton className="h-4 w-36" />
            </TableCell>
            <TableCell>
              <Skeleton className="h-4 w-44" />
            </TableCell>
            <TableCell>
              <Skeleton className="h-5 w-20 rounded-md" />
            </TableCell>
            <TableCell>
              <Skeleton className="h-4 w-32" />
            </TableCell>
            <TableCell>
              <Skeleton className="h-4 w-48" />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}

export default function AuditPage() {
  const { user: currentUser } = useAuth();
  const [logsData, setLogsData] = useState<PaginatedResponse<AuditLog> | null>(
    null
  );
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState<AuditLogFilters>({});
  const [appliedFilters, setAppliedFilters] = useState<AuditLogFilters>({});
  const [users, setUsers] = useState<User[]>([]);
  const [exporting, setExporting] = useState(false);

  useEffect(() => {
    if (currentUser?.is_admin) {
      getUsers(1, 100).then((res) => {
        if (res.data?.data) setUsers(res.data.data);
      });
    }
  }, [currentUser?.is_admin]);

  useEffect(() => {
    async function fetchLogs() {
      setLoading(true);
      const response = await getAuditLogs(page, 10, appliedFilters);
      if (response.data) {
        setLogsData(response.data);
      }
      setLoading(false);
    }
    fetchLogs();
  }, [page, appliedFilters]);

  const totalPages = logsData
    ? Math.ceil(logsData.total / logsData.per_page)
    : 0;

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

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Audit Log
          </h1>
          <p className="text-sm text-slate-500">
            {currentUser?.is_admin
              ? "Track all access control changes and activities"
              : "Track your access request activity"}
          </p>
        </div>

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
                  disabled={exporting || !logsData?.data?.length}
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

        <Card>
          <CardContent className="p-0">
            {loading ? (
              <LoadingSkeleton />
            ) : !logsData?.data || logsData.data.length === 0 ? (
              <div className="text-center py-12 text-slate-500">
                No audit logs found
              </div>
            ) : (
              <>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Timestamp</TableHead>
                      <TableHead>User</TableHead>
                      <TableHead>Action</TableHead>
                      <TableHead>Resource</TableHead>
                      <TableHead>Details</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {logsData.data.map((log) => (
                      <TableRow key={log.id}>
                        <TableCell className="font-mono text-xs text-slate-500 whitespace-nowrap">
                          {new Date(log.created_at).toLocaleString()}
                        </TableCell>
                        <TableCell className="text-sm text-slate-900">
                          {log.user?.email || log.user_id}
                        </TableCell>
                        <TableCell>
                          <Badge className={actionBadgeClassName(log.action)}>
                            {log.action}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-sm text-slate-500">
                          {log.resource_type}
                          {log.resource_id ? (
                            <>
                              :
                              <span className="font-mono">
                                {log.resource_id.slice(0, 8)}...
                              </span>
                            </>
                          ) : (
                            ""
                          )}
                        </TableCell>
                        <TableCell className="text-sm text-slate-500 max-w-xs truncate">
                          {log.metadata
                            ? JSON.stringify(log.metadata)
                            : "-"}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>

                {totalPages > 1 && (
                  <div className="flex items-center justify-between border-t px-4 py-3">
                    <p className="text-sm text-slate-500">
                      Page {page} of {totalPages}
                    </p>
                    <div className="flex gap-2">
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setPage((p) => Math.max(1, p - 1))}
                        disabled={page === 1}
                      >
                        Previous
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          setPage((p) => Math.min(totalPages, p + 1))
                        }
                        disabled={page === totalPages}
                      >
                        Next
                      </Button>
                    </div>
                  </div>
                )}
              </>
            )}
          </CardContent>
        </Card>
      </div>
    </ProtectedLayout>
  );
}
