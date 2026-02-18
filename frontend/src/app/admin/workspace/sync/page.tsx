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
