"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { FileText, Clock, Zap } from "lucide-react";
import { formatDistanceToNow } from "date-fns";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { getMyAccessRequests, getPendingApprovals, getMyRoles, getIntegrationStatus } from "@/lib/api";
import { AccessRequest, Role, IntegrationStatusResponse } from "@/lib/types";
import { Card, CardHeader, CardContent, CardTitle, CardDescription } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";

function getRequesterInitials(requester?: AccessRequest["requester"]): string {
  if (requester?.first_name && requester?.last_name) {
    return `${requester.first_name[0]}${requester.last_name[0]}`.toUpperCase();
  }
  if (requester?.email) {
    return requester.email[0].toUpperCase();
  }
  return "?";
}

function StatCardSkeleton() {
  return (
    <Card>
      <CardContent className="pt-6">
        <Skeleton className="h-9 w-16 mb-2" />
        <Skeleton className="h-4 w-32" />
      </CardContent>
    </Card>
  );
}

function TableSkeleton() {
  return (
    <div className="space-y-3">
      <Skeleton className="h-10 w-full" />
      <Skeleton className="h-10 w-full" />
      <Skeleton className="h-10 w-full" />
    </div>
  );
}

function ApprovalsSkeleton() {
  return (
    <div className="space-y-4">
      {[1, 2, 3].map((i) => (
        <div key={i} className="flex items-center gap-4">
          <Skeleton className="h-10 w-10 rounded-full" />
          <div className="flex-1 space-y-2">
            <Skeleton className="h-4 w-40" />
            <Skeleton className="h-3 w-56" />
          </div>
          <Skeleton className="h-8 w-20" />
        </div>
      ))}
    </div>
  );
}

export default function DashboardPage() {
  const { user } = useAuth();
  const [myRequests, setMyRequests] = useState<AccessRequest[]>([]);
  const [pendingApprovals, setPendingApprovals] = useState<AccessRequest[]>([]);
  const [myRoles, setMyRoles] = useState<Role[]>([]);
  const [integrationStatus, setIntegrationStatus] = useState<IntegrationStatusResponse | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function fetchData() {
      const promises: Promise<unknown>[] = [
        getMyAccessRequests(),
        getPendingApprovals(),
        getMyRoles(),
      ];

      if (user?.is_admin) {
        promises.push(getIntegrationStatus());
      }

      const results = await Promise.all(promises);

      const [requestsRes, approvalsRes, rolesRes] = results as [
        Awaited<ReturnType<typeof getMyAccessRequests>>,
        Awaited<ReturnType<typeof getPendingApprovals>>,
        Awaited<ReturnType<typeof getMyRoles>>,
      ];

      if (requestsRes.data) setMyRequests(requestsRes.data);
      if (approvalsRes.data) setPendingApprovals(approvalsRes.data);
      if (rolesRes.data) setMyRoles(rolesRes.data);

      if (user?.is_admin && results[3]) {
        const integrationRes = results[3] as Awaited<ReturnType<typeof getIntegrationStatus>>;
        if (integrationRes.data) setIntegrationStatus(integrationRes.data);
      }

      setLoading(false);
    }
    fetchData();
  }, [user?.is_admin]);

  const pendingCount = myRequests.filter((r) => r.status === "pending").length;
  const approvedCount = myRequests.filter((r) => r.status === "approved").length;

  function getIntegrationSummary(): string {
    if (!integrationStatus?.integrations?.length) return "No integrations configured";
    const integrations = integrationStatus.integrations;
    const errorCount = integrations.filter((i) => i.status === "error").length;
    if (errorCount > 0) return `${errorCount} with errors`;
    const driftCount = integrations.filter((i) => i.status === "drift").length;
    if (driftCount > 0) return `${driftCount} with drift`;
    return "All in sync";
  }

  function getLatestSyncTime(): string | null {
    if (!integrationStatus?.integrations?.length) return null;
    const syncTimes = integrationStatus.integrations
      .map((i) => i.last_sync_at)
      .filter(Boolean) as string[];
    if (syncTimes.length === 0) return null;
    const latest = syncTimes.sort().reverse()[0];
    return formatDistanceToNow(new Date(latest), { addSuffix: true });
  }

  return (
    <ProtectedLayout>
      <div className="space-y-8">
        {/* Page Header */}
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Welcome back, {user?.first_name || user?.email}
          </h1>
          <p className="text-sm text-slate-500 mt-1">
            Manage your access requests and approvals
          </p>
        </div>

        {/* Stat Cards */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {loading ? (
            <>
              <StatCardSkeleton />
              <StatCardSkeleton />
              <StatCardSkeleton />
            </>
          ) : (
            <>
              {/* My Requests */}
              <Card>
                <CardContent className="pt-6">
                  <div className="flex items-start justify-between">
                    <div>
                      <p className="text-3xl font-semibold text-slate-900">
                        {myRequests.length}
                      </p>
                      <p className="text-sm text-slate-500 mt-1">
                        {pendingCount} pending, {approvedCount} approved
                      </p>
                      <Link
                        href="/requests"
                        className="text-sm text-indigo-600 hover:text-indigo-700 mt-3 inline-block"
                      >
                        View all requests
                      </Link>
                    </div>
                    <FileText className="h-8 w-8 text-slate-300" />
                  </div>
                </CardContent>
              </Card>

              {/* Pending Approvals */}
              <Card>
                <CardContent className="pt-6">
                  <div className="flex items-start justify-between">
                    <div>
                      <p className="text-3xl font-semibold text-slate-900">
                        {pendingApprovals.length}
                      </p>
                      <p className="text-sm text-slate-500 mt-1">
                        Requests awaiting your review
                      </p>
                      <Link
                        href="/approvals"
                        className="text-sm text-indigo-600 hover:text-indigo-700 mt-3 inline-block"
                      >
                        Review now
                      </Link>
                    </div>
                    <Clock className="h-8 w-8 text-slate-300" />
                  </div>
                </CardContent>
              </Card>

              {/* Quick Actions */}
              <Card>
                <CardContent className="pt-6">
                  <div className="flex items-start justify-between">
                    <div className="space-y-3">
                      <p className="text-sm text-slate-500">Quick Actions</p>
                      <Link
                        href="/requests/new"
                        className="text-sm text-indigo-600 hover:text-indigo-700 block"
                      >
                        Request new access
                      </Link>
                      <Link
                        href="/applications"
                        className="text-sm text-indigo-600 hover:text-indigo-700 block"
                      >
                        Browse applications
                      </Link>
                    </div>
                    <Zap className="h-8 w-8 text-slate-300" />
                  </div>
                </CardContent>
              </Card>
            </>
          )}
        </div>

        {/* Integration Sync (Admin Only) */}
        {user?.is_admin && integrationStatus && (
          <Card>
            <CardContent className="pt-6">
              <div className="flex items-start justify-between">
                <div>
                  <p className="text-sm font-medium text-slate-900">
                    Integration Sync
                  </p>
                  <p className="text-sm text-slate-500 mt-1">
                    {integrationStatus.integrations.length} integration{integrationStatus.integrations.length !== 1 ? "s" : ""} &middot; {getIntegrationSummary()}
                  </p>
                  {(() => {
                    const latestSync = getLatestSyncTime();
                    return latestSync ? (
                      <p className="text-xs text-slate-400 mt-1">
                        Last sync: {latestSync}
                      </p>
                    ) : null;
                  })()}
                </div>
                <Button variant="ghost" size="sm" asChild>
                  <Link href="/admin/integrations/sync">View</Link>
                </Button>
              </div>
            </CardContent>
          </Card>
        )}

        {/* My Current Access */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-4">
            <div>
              <CardTitle className="text-lg">My Access</CardTitle>
              <CardDescription>Your current role assignments</CardDescription>
            </div>
            <Link
              href="/applications"
              className="text-sm text-indigo-600 hover:text-indigo-700"
            >
              Request more
            </Link>
          </CardHeader>
          <CardContent>
            {loading ? (
              <TableSkeleton />
            ) : myRoles.length === 0 ? (
              <p className="text-sm text-slate-500 py-4">
                You don&apos;t have any active role assignments.{" "}
                <Link
                  href="/applications"
                  className="text-indigo-600 hover:text-indigo-700"
                >
                  Browse applications
                </Link>{" "}
                to request access.
              </p>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Application</TableHead>
                    <TableHead>Role</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {myRoles.map((role) => (
                    <TableRow key={role.id}>
                      <TableCell className="text-slate-900">
                        {role.application?.name || "\u2014"}
                      </TableCell>
                      <TableCell>
                        <Badge variant="secondary">{role.name}</Badge>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </CardContent>
        </Card>

        {/* Pending Approval Requests */}
        {loading ? (
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Recent Approval Requests</CardTitle>
              <CardDescription>Requests waiting for your review</CardDescription>
            </CardHeader>
            <CardContent>
              <ApprovalsSkeleton />
            </CardContent>
          </Card>
        ) : (
          pendingApprovals.length > 0 && (
            <Card>
              <CardHeader>
                <CardTitle className="text-lg">Recent Approval Requests</CardTitle>
                <CardDescription>Requests waiting for your review</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {pendingApprovals.slice(0, 5).map((request) => (
                    <div
                      key={request.id}
                      className="flex items-center gap-4"
                    >
                      <Avatar className="h-9 w-9">
                        <AvatarFallback className="bg-slate-100 text-slate-600 text-sm">
                          {getRequesterInitials(request.requester)}
                        </AvatarFallback>
                      </Avatar>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-medium text-slate-900 truncate">
                          {request.requester?.first_name
                            ? `${request.requester.first_name} ${request.requester.last_name}`
                            : request.requester?.email}
                        </p>
                        <p className="text-sm text-slate-500 truncate">
                          {request.role?.name} &middot;{" "}
                          {request.role?.application?.name}
                        </p>
                      </div>
                      <Button variant="default" size="sm" asChild>
                        <Link href={`/approvals/${request.id}`}>Review</Link>
                      </Button>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>
          )
        )}
      </div>
    </ProtectedLayout>
  );
}
