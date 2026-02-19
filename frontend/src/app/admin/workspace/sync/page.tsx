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

function parseSyncErrors(item: WorkspaceSyncStatusItem): string[] {
  if (!item.sync_details) return [];
  try {
    const details = JSON.parse(item.sync_details);
    if (Array.isArray(details.errors)) return details.errors;
  } catch { /* invalid JSON */ }
  return [];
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
                        <TableCell className="text-sm">
                          {item.error_message || item.failed_records > 0 ? (
                            <button
                              type="button"
                              onClick={() => setDetailItem(item)}
                              className="text-red-600 hover:text-red-800 underline underline-offset-2 cursor-pointer"
                            >
                              View details
                            </button>
                          ) : (
                            <span className="text-slate-400">—</span>
                          )}
                        </TableCell>
                      </TableRow>
                    ))}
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
            {detailItem && (
              <div className="overflow-y-auto space-y-3 pr-1">
                {detailItem.error_message && (
                  <div>
                    <p className="text-xs font-medium text-slate-500 uppercase tracking-wide mb-1">Error</p>
                    <p className="text-sm text-red-600 bg-red-50 rounded-md p-3 border border-red-100">
                      {detailItem.error_message}
                    </p>
                  </div>
                )}
                {(() => {
                  const errors = parseSyncErrors(detailItem);
                  if (errors.length === 0) return null;
                  return (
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
                  );
                })()}
                {!detailItem.error_message && parseSyncErrors(detailItem).length === 0 && (
                  <p className="text-sm text-slate-400 text-center py-4">No error details available</p>
                )}
              </div>
            )}
          </DialogContent>
        </Dialog>
      </div>
    </ProtectedLayout>
  );
}
