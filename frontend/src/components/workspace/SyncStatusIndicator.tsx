"use client";

import { useState, useEffect } from "react";
import { WorkspaceSyncResponse } from "@/lib/types";

interface SyncStatusIndicatorProps {
  refreshInterval?: number; // milliseconds
  className?: string;
}

export function SyncStatusIndicator({
  refreshInterval = 30000, // 30 seconds
  className = ""
}: SyncStatusIndicatorProps) {
  const [syncStatus, setSyncStatus] = useState<WorkspaceSyncResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchSyncStatus = async () => {
    try {
      const response = await fetch("/api/v1/workspace/sync/status");
      if (!response.ok) {
        throw new Error(`Failed to fetch sync status: ${response.statusText}`);
      }
      const status = await response.json();
      setSyncStatus(status);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to fetch sync status");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchSyncStatus();

    if (refreshInterval > 0) {
      const interval = setInterval(fetchSyncStatus, refreshInterval);
      return () => clearInterval(interval);
    }
  }, [refreshInterval]);

  if (loading) {
    return (
      <div className={`flex items-center space-x-2 ${className}`}>
        <div className="animate-spin rounded-full h-4 w-4 border-2 border-blue-500 border-t-transparent"></div>
        <span className="text-sm text-gray-600">Loading sync status...</span>
      </div>
    );
  }

  if (error || !syncStatus) {
    return (
      <div className={`flex items-center space-x-2 ${className}`}>
        <div className="w-4 h-4 rounded-full bg-gray-400"></div>
        <span className="text-sm text-gray-600">Sync status unavailable</span>
      </div>
    );
  }

  const getActiveSyncInfo = () => {
    if (!syncStatus.active_syncs || syncStatus.active_syncs.length === 0) {
      return null;
    }

    const activeSync = syncStatus.active_syncs[0];
    const progress = activeSync.total_records > 0
      ? Math.round((activeSync.processed_records / activeSync.total_records) * 100)
      : 0;

    return {
      type: activeSync.sync_type,
      status: activeSync.status,
      progress,
      processedRecords: activeSync.processed_records,
      totalRecords: activeSync.total_records,
      startedAt: new Date(activeSync.started_at)
    };
  };

  const getLastSyncInfo = () => {
    if (!syncStatus.recent_history || syncStatus.recent_history.length === 0) {
      return null;
    }

    const lastSync = syncStatus.recent_history[0];
    return {
      type: lastSync.sync_type,
      status: lastSync.status,
      completedAt: lastSync.completed_at ? new Date(lastSync.completed_at) : null,
      startedAt: new Date(lastSync.started_at),
      errorMessage: lastSync.error_message
    };
  };

  const formatTimeAgo = (date: Date) => {
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMins / 60);
    const diffDays = Math.floor(diffHours / 24);

    if (diffMins < 1) return "just now";
    if (diffMins < 60) return `${diffMins}m ago`;
    if (diffHours < 24) return `${diffHours}h ago`;
    return `${diffDays}d ago`;
  };

  const activeSync = getActiveSyncInfo();
  const lastSync = getLastSyncInfo();

  // Show active sync if running
  if (activeSync) {
    return (
      <div className={`flex items-center space-x-3 ${className}`}>
        <div className="flex items-center space-x-2">
          <div className="animate-spin rounded-full h-4 w-4 border-2 border-blue-500 border-t-transparent"></div>
          <div className="text-sm">
            <span className="font-medium text-blue-600">Syncing {activeSync.type.replace('_', ' ')}</span>
            {activeSync.totalRecords > 0 && (
              <div className="text-xs text-gray-600">
                {activeSync.processedRecords}/{activeSync.totalRecords} ({activeSync.progress}%)
              </div>
            )}
          </div>
        </div>
        <div className="w-16 bg-gray-200 rounded-full h-2">
          <div
            className="bg-blue-600 h-2 rounded-full transition-all duration-300"
            style={{ width: `${activeSync.progress}%` }}
          ></div>
        </div>
      </div>
    );
  }

  // Show last sync status
  if (lastSync) {
    const statusColor = lastSync.status === "completed"
      ? "text-green-600"
      : lastSync.status === "failed"
        ? "text-red-600"
        : "text-yellow-600";

    const dotColor = lastSync.status === "completed"
      ? "bg-green-500"
      : lastSync.status === "failed"
        ? "bg-red-500"
        : "bg-yellow-500";

    return (
      <div className={`flex items-center space-x-2 ${className}`}>
        <div className={`w-3 h-3 rounded-full ${dotColor}`}></div>
        <div className="text-sm">
          <span className={`font-medium ${statusColor}`}>
            {lastSync.status === "completed" ? "Sync completed" :
             lastSync.status === "failed" ? "Sync failed" :
             "Sync " + lastSync.status}
          </span>
          <span className="text-gray-600 ml-1">
            {lastSync.completedAt ? formatTimeAgo(lastSync.completedAt) : formatTimeAgo(lastSync.startedAt)}
          </span>
          {lastSync.errorMessage && (
            <div className="text-xs text-red-600 mt-1" title={lastSync.errorMessage}>
              Error: {lastSync.errorMessage.substring(0, 50)}...
            </div>
          )}
        </div>
      </div>
    );
  }

  // No sync data available
  return (
    <div className={`flex items-center space-x-2 ${className}`}>
      <div className="w-3 h-3 rounded-full bg-gray-400"></div>
      <span className="text-sm text-gray-600">No sync data</span>
    </div>
  );
}