"use client";

import { useState, useEffect, useCallback, Fragment } from "react";
import { useRouter } from "next/navigation";
import { GitBranch, Globe, RefreshCw, Loader2, ChevronDown, ChevronRight, AlertCircle } from "lucide-react";
import { formatDistanceToNow } from "date-fns";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import {
  getIntegrationStatus,
  triggerIntegrationSync,
  getIntegrationOperations,
  getWorkspaceSyncStatus,
  triggerWorkspaceSync,
  getWorkspaceSyncDetail,
  getTerraformSyncOperation,
} from "@/lib/api";
import type {
  IntegrationProvider,
  IntegrationStatusResponse,
  TerraformSyncOperation,
  WorkspaceSyncStatusItem,
  WorkspaceSyncType,
  SyncChange,
} from "@/lib/types";
import {
  Card,
  CardHeader,
  CardContent,
  CardTitle,
  CardDescription,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";

// Unified history entry for the sync history table
interface SyncHistoryEntry {
  id: string;
  type: "workspace" | "terraform";
  sync_type?: string;
  provider: string;
  status: string;
  started_at: string;
  duration?: string;
  resources_created: number;
  resources_updated: number;
  resources_deleted: number;
}

// Loaded detail data for an expanded row
interface SyncDetailData {
  changes: SyncChange[];
  errors: string[];
  metadata?: Record<string, unknown>;
  error_message?: string;
}

function providerIcon(provider: string) {
  if (provider.toLowerCase().includes("github")) {
    return <GitBranch className="h-5 w-5 text-slate-600" />;
  }
  return <Globe className="h-5 w-5 text-slate-600" />;
}

function statusBadgeVariant(status: string): "default" | "secondary" | "destructive" | "outline" {
  switch (status) {
    case "in_sync":
    case "completed":
      return "default";
    case "running":
    case "pending":
      return "secondary";
    case "drift":
      return "outline";
    case "error":
    case "failed":
      return "destructive";
    default:
      return "outline";
  }
}

function statusBadgeClass(status: string): string {
  switch (status) {
    case "in_sync":
    case "completed":
      return "bg-green-100 text-green-800 hover:bg-green-100";
    case "running":
    case "pending":
      return "bg-blue-100 text-blue-800 hover:bg-blue-100";
    case "drift":
      return "bg-amber-100 text-amber-800 hover:bg-amber-100";
    case "error":
    case "failed":
      return "bg-red-100 text-red-800 hover:bg-red-100";
    default:
      return "";
  }
}

function formatTime(dateStr?: string): string {
  if (!dateStr) return "Never";
  try {
    return formatDistanceToNow(new Date(dateStr), { addSuffix: true });
  } catch {
    return "Unknown";
  }
}

function mergeHistory(
  workspaceItems: WorkspaceSyncStatusItem[],
  terraformOps: TerraformSyncOperation[]
): SyncHistoryEntry[] {
  const entries: SyncHistoryEntry[] = [];

  for (const ws of workspaceItems) {
    const changeCounts = countChangesFromSyncDetails(ws.sync_details);
    entries.push({
      id: ws.id,
      type: "workspace",
      sync_type: ws.sync_type,
      provider: "Google Workspace",
      status: ws.status,
      started_at: ws.started_at,
      duration:
        ws.completed_at && ws.started_at
          ? formatDuration(ws.started_at, ws.completed_at)
          : undefined,
      resources_created: changeCounts?.created ?? 0,
      resources_updated: changeCounts?.updated ?? 0,
      resources_deleted: changeCounts?.deleted ?? 0,
    });
  }

  for (const op of terraformOps) {
    entries.push({
      id: op.id,
      type: "terraform",
      provider: op.provider || "Terraform",
      status: op.status,
      started_at: op.started_at,
      duration: op.duration,
      resources_created: op.resources_created,
      resources_updated: op.resources_updated,
      resources_deleted: op.resources_deleted,
    });
  }

  entries.sort(
    (a, b) => new Date(b.started_at).getTime() - new Date(a.started_at).getTime()
  );

  return entries;
}

function formatDuration(start: string, end: string): string {
  const ms = new Date(end).getTime() - new Date(start).getTime();
  if (ms <= 0) return "<1s";
  if (ms < 1000) return `${ms}ms`;
  const secs = Math.floor(ms / 1000);
  if (secs < 60) return `${secs}s`;
  const mins = Math.floor(secs / 60);
  const remainSecs = secs % 60;
  return `${mins}m ${remainSecs}s`;
}

function countChangesFromSyncDetails(raw?: string): { created: number; updated: number; deleted: number } | null {
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw);
    const changes: SyncChange[] = Array.isArray(parsed.changes) ? parsed.changes : [];
    if (changes.length === 0) return null;
    let created = 0, updated = 0, deleted = 0;
    for (const c of changes) {
      const action = c.action.toLowerCase();
      if (action === "added" || action === "created" || action === "create") created++;
      else if (action === "updated" || action === "update") updated++;
      else if (action === "removed" || action === "deleted" || action === "delete") deleted++;
    }
    return { created, updated, deleted };
  } catch {
    return null;
  }
}

function HealthCardSkeleton() {
  return (
    <Card>
      <CardContent className="pt-6">
        <div className="flex items-center gap-3 mb-3">
          <Skeleton className="h-5 w-5 rounded" />
          <Skeleton className="h-5 w-28" />
        </div>
        <Skeleton className="h-4 w-20 mb-2" />
        <Skeleton className="h-3 w-36" />
      </CardContent>
    </Card>
  );
}

function actionLabel(action: string): { text: string; className: string } {
  switch (action.toLowerCase()) {
    case "added":
    case "created":
    case "create":
      return { text: "added", className: "text-green-700 bg-green-50" };
    case "removed":
    case "deleted":
    case "delete":
      return { text: "removed", className: "text-red-700 bg-red-50" };
    case "updated":
    case "update":
      return { text: "updated", className: "text-blue-700 bg-blue-50" };
    default:
      return { text: action, className: "text-slate-700 bg-slate-50" };
  }
}

function parseSyncDetails(raw: string | undefined): { changes: SyncChange[]; errors: string[] } {
  if (!raw) return { changes: [], errors: [] };
  try {
    const parsed = JSON.parse(raw);
    return {
      changes: Array.isArray(parsed.changes) ? parsed.changes : [],
      errors: Array.isArray(parsed.errors) ? parsed.errors : [],
    };
  } catch {
    return { changes: [], errors: [] };
  }
}

function SyncDetailPanel({ data, loading: isLoading }: { data: SyncDetailData | null; loading: boolean }) {
  if (isLoading) {
    return (
      <div className="px-4 py-3 flex items-center gap-2 text-sm text-slate-500">
        <Loader2 className="h-4 w-4 animate-spin" />
        Loading details...
      </div>
    );
  }

  if (!data) {
    return (
      <div className="px-4 py-3 text-sm text-slate-400">
        No detail data available.
      </div>
    );
  }

  const hasContent = data.changes.length > 0 || data.errors.length > 0 || data.metadata;

  if (!hasContent) {
    return (
      <div className="px-4 py-3 text-sm text-slate-400">
        No changes recorded for this sync operation.
      </div>
    );
  }

  return (
    <div className="px-4 py-3 space-y-3">
      {data.changes.length > 0 && (
        <div className="space-y-1">
          <p className="text-xs font-medium text-slate-500 uppercase tracking-wide mb-1">
            Changes ({data.changes.length})
          </p>
          <div className="max-h-60 overflow-y-auto space-y-0.5">
            {data.changes.map((change, i) => {
              const label = actionLabel(change.action);
              return (
                <div key={i} className="flex items-start gap-2 text-sm font-mono py-0.5">
                  <span className={`inline-block px-1.5 py-0.5 rounded text-xs font-medium ${label.className}`}>
                    {label.text}
                  </span>
                  <span className="text-slate-600">
                    {change.resource}
                    {change.name && <span className="font-semibold"> {change.name}</span>}
                    {change.group && <span className="text-slate-400"> in {change.group}</span>}
                    {change.detail && <span className="text-slate-400"> ({change.detail})</span>}
                  </span>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {data.metadata && Object.keys(data.metadata).length > 0 && (
        <div className="space-y-1">
          <p className="text-xs font-medium text-slate-500 uppercase tracking-wide mb-1">
            Metadata
          </p>
          <div className="bg-slate-50 rounded p-2 text-xs font-mono text-slate-600 max-h-40 overflow-y-auto">
            {Object.entries(data.metadata).map(([key, value]) => (
              <div key={key}>
                <span className="text-slate-500">{key}:</span>{" "}
                {typeof value === "object" ? JSON.stringify(value) : String(value)}
              </div>
            ))}
          </div>
        </div>
      )}

      {data.errors.length > 0 && (
        <div className="space-y-1">
          <p className="text-xs font-medium text-red-600 uppercase tracking-wide mb-1 flex items-center gap-1">
            <AlertCircle className="h-3 w-3" />
            Errors ({data.errors.length})
          </p>
          <div className="max-h-40 overflow-y-auto space-y-0.5">
            {data.errors.map((err, i) => (
              <div key={i} className="text-sm text-red-600 font-mono py-0.5">
                {err}
              </div>
            ))}
          </div>
        </div>
      )}

      {data.error_message && (
        <div className="text-sm text-red-600 font-mono bg-red-50 rounded p-2">
          {data.error_message}
        </div>
      )}
    </div>
  );
}

function HistoryTableSkeleton() {
  return (
    <div className="space-y-3">
      {[1, 2, 3, 4, 5].map((i) => (
        <Skeleton key={i} className="h-10 w-full" />
      ))}
    </div>
  );
}

export default function IntegrationSyncPage() {
  const { user } = useAuth();
  const router = useRouter();

  const [integrationStatus, setIntegrationStatus] = useState<IntegrationStatusResponse | null>(null);
  const [history, setHistory] = useState<SyncHistoryEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Sync button loading states
  const [syncingWorkspace, setSyncingWorkspace] = useState<WorkspaceSyncType | null>(null);
  const [syncingTerraform, setSyncingTerraform] = useState(false);

  // Expandable detail rows
  const [expandedRows, setExpandedRows] = useState<Set<string>>(new Set());
  const [detailData, setDetailData] = useState<Record<string, SyncDetailData>>({});
  const [detailLoading, setDetailLoading] = useState<Set<string>>(new Set());

  useEffect(() => {
    if (user && !user.is_admin) {
      router.push("/dashboard");
    }
  }, [user, router]);

  const fetchData = useCallback(async () => {
    const [statusRes, opsRes, wsRes] = await Promise.all([
      getIntegrationStatus(),
      getIntegrationOperations(20),
      getWorkspaceSyncStatus(),
    ]);

    if (statusRes.error && opsRes.error && wsRes.error) {
      setError(statusRes.error || opsRes.error || wsRes.error || "Failed to load data");
    } else {
      setError(null);
    }

    if (statusRes.data) {
      setIntegrationStatus(statusRes.data);
    }

    const wsItems = wsRes.data?.recent_history ?? [];
    const tfOps = opsRes.data?.operations ?? [];
    setHistory(mergeHistory(wsItems, tfOps));

    setLoading(false);
  }, []);

  // Initial load
  useEffect(() => {
    if (user?.is_admin) {
      fetchData();
    }
  }, [user, fetchData]);

  // Auto-refresh every 15 seconds
  useEffect(() => {
    if (!user?.is_admin) return;
    const interval = setInterval(fetchData, 15000);
    return () => clearInterval(interval);
  }, [user, fetchData]);

  async function handleWorkspaceSync(syncType: WorkspaceSyncType) {
    setSyncingWorkspace(syncType);
    const res = await triggerWorkspaceSync(syncType);
    if (res.error) {
      setError(res.error);
    } else {
      await fetchData();
    }
    setSyncingWorkspace(null);
  }

  async function handleTerraformSync() {
    setSyncingTerraform(true);
    const res = await triggerIntegrationSync();
    if (res.error) {
      setError(res.error);
    } else {
      await fetchData();
    }
    setSyncingTerraform(false);
  }

  async function toggleDetail(entry: SyncHistoryEntry) {
    const key = `${entry.type}-${entry.id}`;
    if (expandedRows.has(key)) {
      setExpandedRows((prev) => {
        const next = new Set(prev);
        next.delete(key);
        return next;
      });
      return;
    }

    setExpandedRows((prev) => new Set(prev).add(key));

    if (detailData[key]) return;

    setDetailLoading((prev) => new Set(prev).add(key));

    try {
      if (entry.type === "workspace") {
        const res = await getWorkspaceSyncDetail(entry.id);
        if (res.data) {
          const { changes, errors } = parseSyncDetails(res.data.sync_details);
          setDetailData((prev) => ({
            ...prev,
            [key]: {
              changes,
              errors,
              error_message: res.data!.error_message || undefined,
            },
          }));
        } else {
          setDetailData((prev) => ({ ...prev, [key]: { changes: [], errors: [] } }));
        }
      } else {
        const res = await getTerraformSyncOperation(entry.id);
        if (res.data) {
          setDetailData((prev) => ({
            ...prev,
            [key]: {
              changes: [],
              errors: res.data!.error_message ? [res.data!.error_message] : [],
              metadata: res.data!.metadata || undefined,
              error_message: res.data!.error_message || undefined,
            },
          }));
        } else {
          setDetailData((prev) => ({ ...prev, [key]: { changes: [], errors: [] } }));
        }
      }
    } catch {
      setDetailData((prev) => ({ ...prev, [key]: { changes: [], errors: ["Failed to load details"] } }));
    } finally {
      setDetailLoading((prev) => {
        const next = new Set(prev);
        next.delete(key);
        return next;
      });
    }
  }

  if (!user?.is_admin) return null;

  return (
    <ProtectedLayout>
      <div className="space-y-8">
        {/* Page Header */}
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Integration Sync
          </h1>
          <p className="text-sm text-slate-500 mt-1">
            Monitor and manage synchronization across all connected integrations
          </p>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        {/* Integration Health Cards */}
        <div>
          <h2 className="text-lg font-medium text-slate-900 mb-4">Integration Status</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {loading ? (
              <>
                <HealthCardSkeleton />
                <HealthCardSkeleton />
              </>
            ) : integrationStatus?.integrations && integrationStatus.integrations.length > 0 ? (
              integrationStatus.integrations.map((integration: IntegrationProvider) => (
                <Card key={integration.provider}>
                  <CardContent className="pt-6">
                    <div className="flex items-center justify-between mb-3">
                      <div className="flex items-center gap-2">
                        {providerIcon(integration.provider)}
                        <span className="font-medium text-slate-900">
                          {integration.label}
                        </span>
                      </div>
                      <Badge
                        variant={statusBadgeVariant(integration.status)}
                        className={statusBadgeClass(integration.status)}
                      >
                        {integration.status.replace("_", " ")}
                      </Badge>
                    </div>
                    <div className="text-sm text-slate-500 space-y-1">
                      <p>{integration.resource_count} resources managed</p>
                      <p>Last synced {formatTime(integration.last_sync_at)}</p>
                    </div>
                  </CardContent>
                </Card>
              ))
            ) : (
              <Card className="col-span-full">
                <CardContent className="pt-6">
                  <p className="text-sm text-slate-500">
                    No integration status available. Trigger a sync to get started.
                  </p>
                </CardContent>
              </Card>
            )}
          </div>
        </div>

        {/* Sync Controls */}
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Sync Controls</CardTitle>
            <CardDescription>
              Trigger manual synchronization for connected integrations
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-6">
            {/* Workspace Sync */}
            <div>
              <h3 className="text-sm font-medium text-slate-900 mb-3">
                Workspace Sync
              </h3>
              <div className="flex flex-wrap gap-3">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={syncingWorkspace !== null}
                  onClick={() => handleWorkspaceSync("full_sync")}
                >
                  {syncingWorkspace === "full_sync" ? (
                    <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                  ) : (
                    <RefreshCw className="h-4 w-4 mr-2" />
                  )}
                  Full Sync
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={syncingWorkspace !== null}
                  onClick={() => handleWorkspaceSync("groups_only")}
                >
                  {syncingWorkspace === "groups_only" ? (
                    <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                  ) : (
                    <Globe className="h-4 w-4 mr-2" />
                  )}
                  Groups Only
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={syncingWorkspace !== null}
                  onClick={() => handleWorkspaceSync("org_units_only")}
                >
                  {syncingWorkspace === "org_units_only" ? (
                    <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                  ) : (
                    <Globe className="h-4 w-4 mr-2" />
                  )}
                  Org Units Only
                </Button>
              </div>
            </div>

            {/* Terraform Sync */}
            <div>
              <h3 className="text-sm font-medium text-slate-900 mb-3">
                Terraform Sync
              </h3>
              <Button
                variant="outline"
                size="sm"
                disabled={syncingTerraform}
                onClick={handleTerraformSync}
              >
                {syncingTerraform ? (
                  <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                ) : (
                  <RefreshCw className="h-4 w-4 mr-2" />
                )}
                Sync Now
              </Button>
            </div>
          </CardContent>
        </Card>

        {/* Sync History */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-4">
            <div>
              <CardTitle className="text-lg">Sync History</CardTitle>
              <CardDescription>
                Recent synchronization operations across all integrations
              </CardDescription>
            </div>
            {integrationStatus?.worker_running && (
              <Badge variant="secondary" className="bg-blue-100 text-blue-800 hover:bg-blue-100">
                Worker Running
              </Badge>
            )}
          </CardHeader>
          <CardContent>
            {loading ? (
              <HistoryTableSkeleton />
            ) : history.length === 0 ? (
              <p className="text-sm text-slate-500 py-4">
                No sync operations recorded yet. Use the controls above to trigger a sync.
              </p>
            ) : (
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead className="w-8"></TableHead>
                      <TableHead>Type</TableHead>
                      <TableHead>Provider</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Started</TableHead>
                      <TableHead>Duration</TableHead>
                      <TableHead>Changes</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {history.map((entry) => {
                      const rowKey = `${entry.type}-${entry.id}`;
                      const isExpanded = expandedRows.has(rowKey);
                      return (
                        <Fragment key={rowKey}>
                          <TableRow
                            className="cursor-pointer hover:bg-slate-50"
                            onClick={() => toggleDetail(entry)}
                          >
                            <TableCell className="w-8 px-2">
                              {isExpanded ? (
                                <ChevronDown className="h-4 w-4 text-slate-400" />
                              ) : (
                                <ChevronRight className="h-4 w-4 text-slate-400" />
                              )}
                            </TableCell>
                            <TableCell>
                              <Badge
                                variant="outline"
                                className={
                                  entry.type === "workspace"
                                    ? "border-indigo-200 text-indigo-700"
                                    : "border-emerald-200 text-emerald-700"
                                }
                              >
                                {entry.type === "workspace" ? "Workspace" : "Terraform"}
                              </Badge>
                            </TableCell>
                            <TableCell className="text-slate-700">
                              {entry.provider}
                            </TableCell>
                            <TableCell>
                              <Badge
                                variant={statusBadgeVariant(entry.status)}
                                className={statusBadgeClass(entry.status)}
                              >
                                {entry.status}
                              </Badge>
                            </TableCell>
                            <TableCell className="text-slate-500 text-sm">
                              {formatTime(entry.started_at)}
                            </TableCell>
                            <TableCell className="text-slate-500 text-sm">
                              {entry.duration ?? "--"}
                            </TableCell>
                            <TableCell className="text-sm">
                              {entry.resources_created + entry.resources_updated + entry.resources_deleted > 0 ? (
                                <span className="text-slate-600">
                                  {entry.resources_created > 0 && (
                                    <span className="text-green-700">+{entry.resources_created}</span>
                                  )}
                                  {entry.resources_updated > 0 && (
                                    <span className="text-blue-700 ml-1">~{entry.resources_updated}</span>
                                  )}
                                  {entry.resources_deleted > 0 && (
                                    <span className="text-red-700 ml-1">-{entry.resources_deleted}</span>
                                  )}
                                </span>
                              ) : (
                                <span className="text-slate-400">--</span>
                              )}
                            </TableCell>
                          </TableRow>
                          {isExpanded && (
                            <TableRow key={`${rowKey}-detail`}>
                              <TableCell colSpan={7} className="p-0 bg-slate-50/50 border-b">
                                <SyncDetailPanel
                                  data={detailData[rowKey] ?? null}
                                  loading={detailLoading.has(rowKey)}
                                />
                              </TableCell>
                            </TableRow>
                          )}
                        </Fragment>
                      );
                    })}
                  </TableBody>
                </Table>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </ProtectedLayout>
  );
}
