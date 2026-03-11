"use client";

import { useState, useEffect, useCallback } from "react";
import { useRouter } from "next/navigation";
import {
  AlertTriangle,
  CheckCircle2,
  ThumbsUp,
  EyeOff,
  Loader2,
  RefreshCw,
  Search,
} from "lucide-react";
import { formatDistanceToNow } from "date-fns";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import {
  getDriftSummary,
  getDriftEvents,
  remediateDriftEvent,
  triggerDriftScan,
} from "@/lib/api";
import type { DriftSummary, DriftEvent } from "@/lib/types";
import { Card, CardContent } from "@/components/ui/card";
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
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";
import { Skeleton } from "@/components/ui/skeleton";

const PER_PAGE = 20;

function statusBadgeClass(status: string): string {
  switch (status) {
    case "pending":
      return "bg-orange-100 text-orange-800 border-transparent hover:bg-orange-100";
    case "removed":
      return "bg-green-100 text-green-800 border-transparent hover:bg-green-100";
    case "approved":
      return "bg-blue-100 text-blue-800 border-transparent hover:bg-blue-100";
    case "ignored":
      return "bg-slate-100 text-slate-800 border-transparent hover:bg-slate-100";
    default:
      return "";
  }
}

function driftTypeLabel(driftType: string): string {
  switch (driftType) {
    case "unauthorized_access":
      return "Unauthorized Access";
    case "missing_access":
      return "Missing Access";
    default:
      return driftType;
  }
}

function formatTime(dateStr?: string): string {
  if (!dateStr) return "—";
  try {
    return formatDistanceToNow(new Date(dateStr), { addSuffix: true });
  } catch {
    return "Unknown";
  }
}

function SummarySkeleton() {
  return (
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
      {[...Array(4)].map((_, i) => (
        <Card key={i}>
          <CardContent className="pt-6">
            <Skeleton className="h-8 w-16 mb-2" />
            <Skeleton className="h-4 w-24" />
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

function TableSkeleton() {
  return (
    <div className="space-y-3">
      {[1, 2, 3, 4, 5].map((i) => (
        <Skeleton key={i} className="h-10 w-full" />
      ))}
    </div>
  );
}

interface Filters {
  status: string;
  driftType: string;
  startDate: string;
  endDate: string;
}

const emptyFilters: Filters = {
  status: "",
  driftType: "",
  startDate: "",
  endDate: "",
};

export default function DriftDetectionPage() {
  const { user } = useAuth();
  const router = useRouter();

  const [summary, setSummary] = useState<DriftSummary | null>(null);
  const [events, setEvents] = useState<DriftEvent[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [scanning, setScanning] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [processing, setProcessing] = useState<string | null>(null);

  // Pagination
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);

  // Filter state: current input vs applied
  const [filterInput, setFilterInput] = useState<Filters>(emptyFilters);
  const [appliedFilters, setAppliedFilters] = useState<Filters>(emptyFilters);

  useEffect(() => {
    if (user && !user.is_admin) {
      router.push("/dashboard");
    }
  }, [user, router]);

  const fetchData = useCallback(async () => {
    const [summaryRes, eventsRes] = await Promise.all([
      getDriftSummary(),
      getDriftEvents({
        status:
          appliedFilters.status && appliedFilters.status !== "all"
            ? appliedFilters.status
            : undefined,
        start_date: appliedFilters.startDate
          ? new Date(appliedFilters.startDate).toISOString()
          : undefined,
        end_date: appliedFilters.endDate
          ? new Date(appliedFilters.endDate + "T23:59:59").toISOString()
          : undefined,
        page,
        per_page: PER_PAGE,
      }),
    ]);

    if (summaryRes.error || eventsRes.error) {
      setError(
        summaryRes.error || eventsRes.error || "Failed to load data"
      );
    } else {
      setError(null);
    }

    if (summaryRes.data) {
      setSummary(summaryRes.data);
    }

    let eventsList = eventsRes.data ?? [];

    // Client-side drift type filter
    if (
      appliedFilters.driftType &&
      appliedFilters.driftType !== "all"
    ) {
      eventsList = eventsList.filter(
        (e) => e.drift_type === appliedFilters.driftType
      );
    }

    setEvents(eventsList);
    setTotalPages(eventsRes.meta?.total_pages ?? 1);
    setLoading(false);
    setRefreshing(false);
  }, [appliedFilters, page]);

  // Initial load
  useEffect(() => {
    if (user?.is_admin) {
      fetchData();
    }
  }, [user, fetchData]);

  // Auto-refresh every 30 seconds
  useEffect(() => {
    if (!user?.is_admin) return;
    const interval = setInterval(fetchData, 30000);
    return () => clearInterval(interval);
  }, [user, fetchData]);

  function handleApplyFilters() {
    setPage(1);
    setAppliedFilters({ ...filterInput });
  }

  function handleClearFilters() {
    setPage(1);
    setFilterInput(emptyFilters);
    setAppliedFilters(emptyFilters);
  }

  function handleRefresh() {
    setRefreshing(true);
    fetchData();
  }

  async function handleScan() {
    setScanning(true);
    const res = await triggerDriftScan();
    setScanning(false);
    if (res.error) {
      setError(res.error);
    } else {
      fetchData();
    }
  }

  async function handleRemove(id: string) {
    if (
      !confirm(
        "Remove this user from the GitHub team? This will revoke their access."
      )
    )
      return;
    setProcessing(id);
    const res = await remediateDriftEvent(id, "remove_from_github");
    setProcessing(null);
    if (res.error) {
      setError(res.error);
    } else {
      fetchData();
    }
  }

  async function handleApprove(id: string) {
    if (
      !confirm(
        "Approve this drift by adding the user to the corresponding Google group?"
      )
    )
      return;
    setProcessing(id);
    const res = await remediateDriftEvent(id, "add_to_google_group");
    setProcessing(null);
    if (res.error) {
      setError(res.error);
    } else {
      fetchData();
    }
  }

  async function handleIgnore(id: string) {
    const notes = window.prompt(
      "Provide a reason for ignoring this drift event (required):"
    );
    if (!notes) return;
    setProcessing(id);
    const res = await remediateDriftEvent(id, "ignore", notes);
    setProcessing(null);
    if (res.error) {
      setError(res.error);
    } else {
      fetchData();
    }
  }

  if (!user?.is_admin) return null;

  return (
    <ProtectedLayout>
      <div className="space-y-8">
        {/* Page Header */}
        <div className="flex items-start justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
              Drift Detection
            </h1>
            <p className="text-sm text-slate-500 mt-1">
              GitHub team membership drift from Google Workspace groups
            </p>
            {summary?.last_scan_at && (
              <p className="text-xs text-slate-400 mt-1">
                Last scan: {formatTime(summary.last_scan_at)}
              </p>
            )}
          </div>
          <div className="flex items-center gap-3">
            <Button
              variant="outline"
              size="sm"
              onClick={handleScan}
              disabled={scanning}
            >
              {scanning ? (
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
              ) : (
                <Search className="h-4 w-4 mr-2" />
              )}
              Scan Now
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={handleRefresh}
              disabled={refreshing}
            >
              {refreshing ? (
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
              ) : (
                <RefreshCw className="h-4 w-4 mr-2" />
              )}
              Refresh
            </Button>
          </div>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        {/* Summary Cards */}
        {loading ? (
          <SummarySkeleton />
        ) : (
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-orange-700">
                      {summary?.total_pending ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Pending</p>
                    <p className="text-xs text-slate-400 mt-1">
                      {summary?.pending_last_24h ?? 0} in last 24h
                    </p>
                  </div>
                  <AlertTriangle className="h-8 w-8 text-orange-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-green-700">
                      {summary?.total_removed ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Removed</p>
                  </div>
                  <CheckCircle2 className="h-8 w-8 text-green-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-blue-700">
                      {summary?.total_approved ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Approved</p>
                  </div>
                  <ThumbsUp className="h-8 w-8 text-blue-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-slate-700">
                      {summary?.total_ignored ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Ignored</p>
                  </div>
                  <EyeOff className="h-8 w-8 text-slate-300" />
                </div>
              </CardContent>
            </Card>
          </div>
        )}

        {/* Filter Bar */}
        <Card>
          <CardContent className="pt-6">
            <div className="flex flex-wrap items-end gap-4">
              <div className="w-40">
                <label className="text-sm font-medium text-slate-700 mb-1 block">
                  Status
                </label>
                <Select
                  value={filterInput.status}
                  onValueChange={(value) =>
                    setFilterInput((prev) => ({ ...prev, status: value }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="All statuses" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">All statuses</SelectItem>
                    <SelectItem value="pending">Pending</SelectItem>
                    <SelectItem value="removed">Removed</SelectItem>
                    <SelectItem value="approved">Approved</SelectItem>
                    <SelectItem value="ignored">Ignored</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="w-48">
                <label className="text-sm font-medium text-slate-700 mb-1 block">
                  Drift Type
                </label>
                <Select
                  value={filterInput.driftType}
                  onValueChange={(value) =>
                    setFilterInput((prev) => ({
                      ...prev,
                      driftType: value,
                    }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="All types" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">All types</SelectItem>
                    <SelectItem value="unauthorized_access">
                      Unauthorized Access
                    </SelectItem>
                    <SelectItem value="missing_access">
                      Missing Access
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="w-40">
                <label className="text-sm font-medium text-slate-700 mb-1 block">
                  Start Date
                </label>
                <Input
                  type="date"
                  value={filterInput.startDate}
                  onChange={(e) =>
                    setFilterInput((prev) => ({
                      ...prev,
                      startDate: e.target.value,
                    }))
                  }
                />
              </div>

              <div className="w-40">
                <label className="text-sm font-medium text-slate-700 mb-1 block">
                  End Date
                </label>
                <Input
                  type="date"
                  value={filterInput.endDate}
                  onChange={(e) =>
                    setFilterInput((prev) => ({
                      ...prev,
                      endDate: e.target.value,
                    }))
                  }
                />
              </div>

              <div className="flex gap-2">
                <Button size="sm" onClick={handleApplyFilters}>
                  Apply
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={handleClearFilters}
                >
                  Clear
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* Events Table */}
        <Card>
          <CardContent className="pt-6">
            {loading ? (
              <TableSkeleton />
            ) : events.length === 0 ? (
              <p className="text-sm text-slate-500 py-4">
                No drift events found.
              </p>
            ) : (
              <>
                <div className="overflow-x-auto">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Status</TableHead>
                        <TableHead>Type</TableHead>
                        <TableHead>GitHub User</TableHead>
                        <TableHead>GitHub Team</TableHead>
                        <TableHead>Google Group</TableHead>
                        <TableHead>Detected</TableHead>
                        <TableHead>Actions</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {events.map((event) => (
                        <TableRow key={event.id}>
                          <TableCell>
                            <Badge
                              variant="outline"
                              className={statusBadgeClass(
                                event.remediation_status
                              )}
                            >
                              {event.remediation_status.charAt(0).toUpperCase() +
                                event.remediation_status.slice(1)}
                            </Badge>
                          </TableCell>
                          <TableCell className="text-slate-700">
                            {driftTypeLabel(event.drift_type)}
                          </TableCell>
                          <TableCell className="text-slate-700">
                            {event.external_user}
                          </TableCell>
                          <TableCell className="text-slate-700">
                            {event.external_resource}
                          </TableCell>
                          <TableCell className="text-slate-700">
                            {event.google_group_email ?? "—"}
                          </TableCell>
                          <TableCell className="text-slate-500 text-sm whitespace-nowrap">
                            {formatTime(event.detected_at)}
                          </TableCell>
                          <TableCell>
                            {event.remediation_status === "pending" && (
                              <div className="flex gap-1">
                                <Button
                                  variant="outline"
                                  size="sm"
                                  className="text-red-600 border-red-200 hover:bg-red-50"
                                  disabled={processing === event.id}
                                  onClick={() => handleRemove(event.id)}
                                >
                                  {processing === event.id ? (
                                    <Loader2 className="h-3 w-3 animate-spin" />
                                  ) : (
                                    "Remove"
                                  )}
                                </Button>
                                <Button
                                  variant="outline"
                                  size="sm"
                                  className="text-green-600 border-green-200 hover:bg-green-50"
                                  disabled={processing === event.id}
                                  onClick={() => handleApprove(event.id)}
                                >
                                  {processing === event.id ? (
                                    <Loader2 className="h-3 w-3 animate-spin" />
                                  ) : (
                                    "Approve"
                                  )}
                                </Button>
                                <Button
                                  variant="outline"
                                  size="sm"
                                  className="text-slate-600 border-slate-200 hover:bg-slate-50"
                                  disabled={processing === event.id}
                                  onClick={() => handleIgnore(event.id)}
                                >
                                  {processing === event.id ? (
                                    <Loader2 className="h-3 w-3 animate-spin" />
                                  ) : (
                                    "Ignore"
                                  )}
                                </Button>
                              </div>
                            )}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>

                {/* Pagination */}
                <div className="flex items-center justify-between mt-4 pt-4 border-t">
                  <p className="text-sm text-slate-500">
                    Page {page} of {totalPages}
                  </p>
                  <div className="flex gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={page <= 1}
                      onClick={() => setPage((p) => Math.max(1, p - 1))}
                    >
                      Previous
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={page >= totalPages}
                      onClick={() => setPage((p) => p + 1)}
                    >
                      Next
                    </Button>
                  </div>
                </div>
              </>
            )}
          </CardContent>
        </Card>
      </div>
    </ProtectedLayout>
  );
}
