"use client";

import { useState, useEffect, useCallback } from "react";
import { useRouter } from "next/navigation";
import {
  CheckCircle2,
  XCircle,
  Clock,
  SkipForward,
  Loader2,
  RefreshCw,
  ShieldCheck,
  RotateCcw,
} from "lucide-react";
import { formatDistanceToNow } from "date-fns";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { getRevocationSummary, getRevocationEvents, retryRevocationEvent, resolveRevocationEvent } from "@/lib/api";
import type { RevocationSummary, RevocationEventEntry } from "@/lib/types";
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

export function statusBadgeClass(action: string): string {
  if (action.includes("completed"))
    return "bg-green-100 text-green-800 border-transparent hover:bg-green-100";
  if (action.includes("failed"))
    return "bg-red-100 text-red-800 border-transparent hover:bg-red-100";
  if (action.includes("queued"))
    return "bg-blue-100 text-blue-800 border-transparent hover:bg-blue-100";
  if (action.includes("skipped"))
    return "bg-slate-100 text-slate-800 border-transparent hover:bg-slate-100";
  if (action.includes("resolved"))
    return "bg-purple-100 text-purple-800 border-transparent hover:bg-purple-100";
  return "";
}

export function statusLabel(action: string): string {
  if (action.includes("completed")) return "Completed";
  if (action.includes("failed")) return "Failed";
  if (action.includes("queued")) return "Queued";
  if (action.includes("skipped")) return "Skipped";
  if (action.includes("resolved")) return "Resolved";
  return action;
}

export function formatTime(dateStr?: string): string {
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
  userEmail: string;
  startDate: string;
  endDate: string;
}

const emptyFilters: Filters = {
  status: "",
  userEmail: "",
  startDate: "",
  endDate: "",
};

export default function RevocationMonitoringPage() {
  const { user } = useAuth();
  const router = useRouter();

  const [summary, setSummary] = useState<RevocationSummary | null>(null);
  const [events, setEvents] = useState<RevocationEventEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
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
      getRevocationSummary(),
      getRevocationEvents({
        status: appliedFilters.status && appliedFilters.status !== "all" ? appliedFilters.status : undefined,
        user_email: appliedFilters.userEmail || undefined,
        start_date: appliedFilters.startDate ? new Date(appliedFilters.startDate).toISOString() : undefined,
        end_date: appliedFilters.endDate ? new Date(appliedFilters.endDate + "T23:59:59").toISOString() : undefined,
        page,
        per_page: PER_PAGE,
      }),
    ]);

    if (summaryRes.error || eventsRes.error) {
      setError(summaryRes.error || eventsRes.error || "Failed to load data");
    } else {
      setError(null);
    }

    if (summaryRes.data) {
      setSummary(summaryRes.data);
    }

    const eventsList = eventsRes.data ?? [];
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

  async function handleRetry(id: string) {
    setProcessing(id);
    const res = await retryRevocationEvent(id);
    setProcessing(null);
    if (res.error) {
      setError(res.error);
    } else {
      fetchData();
    }
  }

  async function handleResolve(id: string) {
    if (!confirm("Mark this event as manually resolved? This will not re-attempt the revocation.")) return;
    setProcessing(id);
    const res = await resolveRevocationEvent(id);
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
              Revocation Monitoring
            </h1>
            <p className="text-sm text-slate-500 mt-1">
              Track access revocation events across the pipeline
            </p>
          </div>
          <div className="flex items-center gap-3">
            {/* NATS connection indicator */}
            <div className="flex items-center gap-2 text-sm text-slate-500">
              <span
                className={`inline-block h-2.5 w-2.5 rounded-full ${
                  summary?.nats_connected
                    ? "bg-green-500"
                    : "bg-red-500"
                }`}
              />
              NATS {summary?.nats_connected ? "Connected" : "Disconnected"}
            </div>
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
          <div className="grid grid-cols-2 lg:grid-cols-5 gap-4">
            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-green-700">
                      {summary?.total_completed ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Completed</p>
                    <p className="text-xs text-slate-400 mt-1">
                      {summary?.completed_last_24h ?? 0} in last 24h
                    </p>
                  </div>
                  <CheckCircle2 className="h-8 w-8 text-green-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-red-700">
                      {summary?.total_failed ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Failed</p>
                    <p className="text-xs text-slate-400 mt-1">
                      {summary?.failed_last_24h ?? 0} in last 24h
                    </p>
                  </div>
                  <XCircle className="h-8 w-8 text-red-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-blue-700">
                      {summary?.total_queued ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Queued</p>
                  </div>
                  <Clock className="h-8 w-8 text-blue-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-slate-700">
                      {summary?.total_skipped ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Skipped</p>
                  </div>
                  <SkipForward className="h-8 w-8 text-slate-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-purple-700">
                      {summary?.total_resolved ?? 0}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Resolved</p>
                  </div>
                  <ShieldCheck className="h-8 w-8 text-purple-300" />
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
                    <SelectItem value="queued">Queued</SelectItem>
                    <SelectItem value="completed">Completed</SelectItem>
                    <SelectItem value="failed">Failed</SelectItem>
                    <SelectItem value="skipped">Skipped</SelectItem>
                    <SelectItem value="resolved">Resolved</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="w-56">
                <label className="text-sm font-medium text-slate-700 mb-1 block">
                  User Email
                </label>
                <Input
                  placeholder="Filter by email..."
                  value={filterInput.userEmail}
                  onChange={(e) =>
                    setFilterInput((prev) => ({
                      ...prev,
                      userEmail: e.target.value,
                    }))
                  }
                />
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
                No revocation events found.
              </p>
            ) : (
              <>
                <div className="overflow-x-auto">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Status</TableHead>
                        <TableHead>User</TableHead>
                        <TableHead>Application</TableHead>
                        <TableHead>Details</TableHead>
                        <TableHead>Time</TableHead>
                        <TableHead>Actions</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {events.map((event) => (
                        <TableRow key={event.id}>
                          <TableCell>
                            <Badge
                              variant="outline"
                              className={statusBadgeClass(event.action)}
                            >
                              {statusLabel(event.action)}
                            </Badge>
                          </TableCell>
                          <TableCell className="text-slate-700">
                            {event.user_email ?? "—"}
                          </TableCell>
                          <TableCell className="text-slate-700">
                            {event.application_name ?? "—"}
                          </TableCell>
                          <TableCell className="text-sm max-w-xs truncate">
                            {event.error ? (
                              <span className="text-red-600">
                                {event.error}
                                {event.attempts
                                  ? ` (attempt ${event.attempts})`
                                  : ""}
                              </span>
                            ) : event.reason ? (
                              <span className="text-slate-600">
                                {event.reason}
                              </span>
                            ) : event.google_group_email ? (
                              <span className="text-slate-600">
                                Group: {event.google_group_email}
                              </span>
                            ) : (
                              "—"
                            )}
                          </TableCell>
                          <TableCell className="text-slate-500 text-sm whitespace-nowrap">
                            {formatTime(event.created_at)}
                          </TableCell>
                          <TableCell>
                            {event.action.includes("failed") && (
                              <div className="flex gap-1">
                                <Button
                                  variant="outline"
                                  size="sm"
                                  disabled={processing === event.id}
                                  onClick={() => handleRetry(event.id)}
                                >
                                  {processing === event.id ? (
                                    <Loader2 className="h-3 w-3 animate-spin" />
                                  ) : (
                                    <RotateCcw className="h-3 w-3 mr-1" />
                                  )}
                                  Retry
                                </Button>
                                <Button
                                  variant="outline"
                                  size="sm"
                                  disabled={processing === event.id}
                                  onClick={() => handleResolve(event.id)}
                                >
                                  <ShieldCheck className="h-3 w-3 mr-1" />
                                  Resolve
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
                  <p className="text-sm text-slate-500">Page {page} of {totalPages}</p>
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
