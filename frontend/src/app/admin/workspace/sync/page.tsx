"use client";

import { useState, useEffect, useCallback } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getWorkspaceSyncStatus, triggerWorkspaceSync } from "@/lib/api";
import { SyncStatusIndicator } from "@/components/workspace";
import type { WorkspaceSyncResponse, WorkspaceSyncType, WorkspaceSyncStatusItem } from "@/lib/types";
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
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { RefreshCw } from "lucide-react";
import { formatDistanceToNow } from "date-fns";

const SYNC_TYPES: { type: WorkspaceSyncType; label: string }[] = [
  { type: "full_sync", label: "Full Sync" },
  { type: "groups_only", label: "Groups Only" },
  { type: "org_units_only", label: "Org Units Only" },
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

interface SyncSummary {
  groups_synced?: number;
  members_synced?: number;
  org_units_synced?: number;
  groups?: string[];
  members_by_group?: Record<string, number>;
  org_units?: string[];
  is_delta_sync?: boolean;
  changes_detected?: number;
  efficiency_gained?: number;
}

function parseSyncDetails(item: WorkspaceSyncStatusItem): { summary: SyncSummary | null; errors: string[] } {
  if (!item.sync_details) return { summary: null, errors: [] };
  try {
    const details = JSON.parse(item.sync_details);
    return {
      summary: details.summary ?? null,
      errors: Array.isArray(details.errors) ? details.errors : [],
    };
  } catch {
    return { summary: null, errors: [] };
  }
}

function resultSummaryText(item: WorkspaceSyncStatusItem): string | null {
  const { summary } = parseSyncDetails(item);
  if (!summary) return null;
  const parts: string[] = [];
  if (summary.groups_synced !== undefined && summary.groups_synced > 0) parts.push(`${summary.groups_synced} groups`);
  if (summary.members_synced !== undefined && summary.members_synced > 0) parts.push(`${summary.members_synced} members`);
  if (summary.org_units_synced !== undefined && summary.org_units_synced > 0) parts.push(`${summary.org_units_synced} org units`);
  return parts.length > 0 ? parts.join(", ") : null;
}

export default function WorkspaceSyncPage() {
  const [syncData, setSyncData] = useState<WorkspaceSyncResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [triggering, setTriggering] = useState<WorkspaceSyncType | null>(null);
  const [detailItem, setDetailItem] = useState<WorkspaceSyncStatusItem | null>(null);
  const [refreshing, setRefreshing] = useState(false);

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

  async function handleRefresh() {
    setRefreshing(true);
    await loadSyncStatus();
    setRefreshing(false);
  }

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
          <Button variant="outline" size="sm" onClick={handleRefresh} disabled={refreshing}>
            <RefreshCw className={`h-4 w-4 mr-1 ${refreshing ? "animate-spin" : ""}`} />
            Refresh
          </Button>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        <SyncStatusIndicator refreshInterval={15000} />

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
                      <TableHead>Result</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {syncData.recent_history.map((item) => {
                      const summary = resultSummaryText(item);
                      const hasErrors = !!item.error_message || item.failed_records > 0;
                      return (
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
                          <TableCell className="text-sm">
                            <button
                              type="button"
                              onClick={() => setDetailItem(item)}
                              className={`underline underline-offset-2 cursor-pointer ${hasErrors ? "text-red-600 hover:text-red-800" : "text-slate-600 hover:text-slate-800"}`}
                            >
                              {hasErrors
                                ? "View errors"
                                : summary ?? "View details"}
                            </button>
                          </TableCell>
                        </TableRow>
                      );
                    })}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        )}
        <Dialog open={detailItem !== null} onOpenChange={(open) => !open && setDetailItem(null)}>
          <DialogContent className="max-w-lg max-h-[80vh] flex flex-col">
            <DialogHeader>
              <DialogTitle>Sync Details</DialogTitle>
              {detailItem && (
                <DialogDescription>
                  <Badge variant="outline" className="mr-2">{detailItem.sync_type}</Badge>
                  <Badge variant={statusColor(detailItem.status)}>{detailItem.status}</Badge>
                  <span className="ml-2 text-slate-500">
                    {detailItem.processed_records}/{detailItem.total_records} records
                    {detailItem.failed_records > 0 && ` (${detailItem.failed_records} failed)`}
                  </span>
                </DialogDescription>
              )}
            </DialogHeader>
            {detailItem && (() => {
              const { summary, errors } = parseSyncDetails(detailItem);
              return (
                <div className="overflow-y-auto space-y-3 pr-1">
                  {summary && (
                    <div>
                      <p className="text-xs font-medium text-slate-500 uppercase tracking-wide mb-1">Summary</p>
                      <div className="grid grid-cols-3 gap-2">
                        {summary.groups_synced !== undefined && (
                          <div className="bg-slate-50 rounded-md p-2 border border-slate-100 text-center">
                            <p className="text-lg font-semibold text-slate-800">{summary.groups_synced}</p>
                            <p className="text-xs text-slate-500">Groups</p>
                          </div>
                        )}
                        {summary.members_synced !== undefined && (
                          <div className="bg-slate-50 rounded-md p-2 border border-slate-100 text-center">
                            <p className="text-lg font-semibold text-slate-800">{summary.members_synced}</p>
                            <p className="text-xs text-slate-500">Members</p>
                          </div>
                        )}
                        {summary.org_units_synced !== undefined && (
                          <div className="bg-slate-50 rounded-md p-2 border border-slate-100 text-center">
                            <p className="text-lg font-semibold text-slate-800">{summary.org_units_synced}</p>
                            <p className="text-xs text-slate-500">Org Units</p>
                          </div>
                        )}
                      </div>
                      {summary.is_delta_sync && (
                        <p className="text-xs text-slate-500 mt-1.5">
                          Delta sync: {summary.changes_detected} changes detected, {summary.efficiency_gained?.toFixed(1)}% efficiency gained
                        </p>
                      )}
                      {summary.groups && summary.groups.length > 0 && (
                        <div className="mt-3">
                          <p className="text-xs font-medium text-slate-500 uppercase tracking-wide mb-1">Groups</p>
                          <div className="flex flex-wrap gap-1.5">
                            {summary.groups.map((name) => (
                              <Badge key={name} variant="outline" className="text-xs">
                                {name}
                                {summary.members_by_group?.[name] !== undefined && (
                                  <span className="ml-1 text-slate-400">({summary.members_by_group[name]})</span>
                                )}
                              </Badge>
                            ))}
                          </div>
                        </div>
                      )}
                      {summary.org_units && summary.org_units.length > 0 && (
                        <div className="mt-3">
                          <p className="text-xs font-medium text-slate-500 uppercase tracking-wide mb-1">Org Units</p>
                          <div className="flex flex-wrap gap-1.5">
                            {summary.org_units.map((name) => (
                              <Badge key={name} variant="outline" className="text-xs">{name}</Badge>
                            ))}
                          </div>
                        </div>
                      )}
                    </div>
                  )}
                  {detailItem.error_message && (
                    <div>
                      <p className="text-xs font-medium text-slate-500 uppercase tracking-wide mb-1">Error</p>
                      <p className="text-sm text-red-600 bg-red-50 rounded-md p-3 border border-red-100">
                        {detailItem.error_message}
                      </p>
                    </div>
                  )}
                  {errors.length > 0 && (
                    <div>
                      <p className="text-xs font-medium text-slate-500 uppercase tracking-wide mb-1">
                        Failed Records ({errors.length})
                      </p>
                      <ul className="space-y-1.5">
                        {errors.map((err, i) => (
                          <li key={i} className="text-sm text-red-600 bg-red-50 rounded-md p-2 border border-red-100 break-words">
                            {err}
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}
                  {!summary && !detailItem.error_message && errors.length === 0 && (
                    <p className="text-sm text-slate-400 text-center py-4">No details available</p>
                  )}
                </div>
              );
            })()}
          </DialogContent>
        </Dialog>
      </div>
    </ProtectedLayout>
  );
}
