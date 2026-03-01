"use client";

import { useState, useEffect, useCallback } from "react";
import { useRouter } from "next/navigation";
import { GitBranch, Globe, RefreshCw, Loader2 } from "lucide-react";
import { formatDistanceToNow } from "date-fns";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import {
  getIntegrationStatus,
  triggerIntegrationSync,
  getIntegrationOperations,
  getWorkspaceSyncStatus,
  triggerWorkspaceSync,
} from "@/lib/api";
import type {
  IntegrationProvider,
  IntegrationStatusResponse,
  TerraformSyncOperation,
  WorkspaceSyncStatusItem,
  WorkspaceSyncType,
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
  provider: string;
  status: string;
  started_at: string;
  duration?: string;
  resources_created: number;
  resources_updated: number;
  resources_deleted: number;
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
    entries.push({
      id: ws.id,
      type: "workspace",
      provider: "Google Workspace",
      status: ws.status,
      started_at: ws.started_at,
      duration:
        ws.completed_at && ws.started_at
          ? formatDuration(ws.started_at, ws.completed_at)
          : undefined,
      resources_created: ws.total_records,
      resources_updated: ws.processed_records,
      resources_deleted: ws.failed_records,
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
  if (ms < 1000) return `${ms}ms`;
  const secs = Math.floor(ms / 1000);
  if (secs < 60) return `${secs}s`;
  const mins = Math.floor(secs / 60);
  const remainSecs = secs % 60;
  return `${mins}m ${remainSecs}s`;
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
                      <TableHead>Type</TableHead>
                      <TableHead>Provider</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Started</TableHead>
                      <TableHead>Duration</TableHead>
                      <TableHead>Changes</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {history.map((entry) => (
                      <TableRow key={`${entry.type}-${entry.id}`}>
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
                    ))}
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
