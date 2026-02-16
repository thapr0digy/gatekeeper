"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { X, AlertTriangle, CheckCircle2 } from "lucide-react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getMyAccessRequests, cancelAccessRequest } from "@/lib/api";
import { AccessRequest } from "@/lib/types";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";

const statusBadgeStyles: Record<string, string> = {
  pending: "border-amber-200 bg-amber-50 text-amber-700",
  approved: "border-green-200 bg-green-50 text-green-700",
  rejected: "border-red-200 bg-red-50 text-red-700",
  revoked: "border-red-200 bg-red-50 text-red-700",
  expired: "border-slate-200 bg-slate-50 text-slate-700",
};

function StatusBadge({ status }: { status: AccessRequest["status"] }) {
  return (
    <Badge variant="outline" className={cn(statusBadgeStyles[status] || statusBadgeStyles.pending)}>
      {status}
    </Badge>
  );
}

function ApprovalProgress({ request }: { request: AccessRequest }) {
  const needsManager = request.requester?.manager_id != null;
  const needsOwner = request.role?.application?.owner_ids != null && request.role?.application?.owner_ids.length > 0;

  if (!needsManager && !needsOwner) {
    return <span className="text-xs text-slate-500">Admin approval only</span>;
  }

  return (
    <div className="flex flex-col gap-1 text-xs">
      {needsManager && (
        <div className="flex items-center gap-1">
          <span className="text-slate-500">Manager:</span>
          {request.manager_status === "approved" ? (
            <span className="text-green-600 font-medium">Approved</span>
          ) : request.manager_status === "rejected" ? (
            <span className="text-red-600 font-medium">Rejected</span>
          ) : (
            <span className="text-amber-600">Pending</span>
          )}
        </div>
      )}
      {needsOwner && (
        <div className="flex items-center gap-1">
          <span className="text-slate-500">Owner:</span>
          {request.owner_status === "approved" ? (
            <span className="text-green-600 font-medium">Approved</span>
          ) : request.owner_status === "rejected" ? (
            <span className="text-red-600 font-medium">Rejected</span>
          ) : (
            <span className="text-amber-600">Pending</span>
          )}
        </div>
      )}
    </div>
  );
}

function RejectionDetails({ request }: { request: AccessRequest }) {
  if (request.status !== "rejected") return null;

  const rejectedByManager = request.manager_status === "rejected";
  const rejectedByOwner = request.owner_status === "rejected";

  return (
    <div className="mt-2 p-3 bg-red-50 border border-red-100 rounded-md">
      <div className="flex items-start gap-2">
        <AlertTriangle className="w-4 h-4 text-red-500 mt-0.5 flex-shrink-0" />
        <div className="flex-1">
          <p className="text-sm font-medium text-red-800">Request Rejected</p>
          {request.rejection_message && (
            <p className="text-sm text-red-700 mt-1">{request.rejection_message}</p>
          )}
          <div className="text-xs text-red-600 mt-2">
            {rejectedByManager && request.manager_reviewer && (
              <p>
                Rejected by manager: {request.manager_reviewer.first_name} {request.manager_reviewer.last_name}
                {request.manager_reviewed_at && (
                  <span className="text-red-500"> on {new Date(request.manager_reviewed_at).toLocaleDateString()}</span>
                )}
              </p>
            )}
            {rejectedByOwner && request.owner_reviewer && (
              <p>
                Rejected by owner: {request.owner_reviewer.first_name} {request.owner_reviewer.last_name}
                {request.owner_reviewed_at && (
                  <span className="text-red-500"> on {new Date(request.owner_reviewed_at).toLocaleDateString()}</span>
                )}
              </p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function RequestsLoadingSkeleton() {
  return (
    <div className="space-y-4">
      {[1, 2, 3].map((i) => (
        <Card key={i}>
          <CardContent className="p-4">
            <div className="flex items-start justify-between">
              <div className="flex-1 space-y-2">
                <div className="flex items-center gap-3">
                  <Skeleton className="h-5 w-40" />
                  <Skeleton className="h-5 w-16 rounded-md" />
                </div>
                <Skeleton className="h-4 w-28" />
              </div>
              <div className="space-y-1">
                <Skeleton className="h-4 w-32 ml-auto" />
                <Skeleton className="h-4 w-28 ml-auto" />
              </div>
            </div>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

export default function RequestsPage() {
  const [requests, setRequests] = useState<AccessRequest[]>([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState<string>("all");
  const [pauseRefresh, setPauseRefresh] = useState(false);

  async function fetchRequests() {
    const response = await getMyAccessRequests();
    if (response.data) {
      setRequests(response.data);
    }
    setLoading(false);
  }

  useEffect(() => {
    fetchRequests();

    // Auto-refresh every 10 seconds
    const interval = setInterval(() => {
      if (!pauseRefresh) {
        fetchRequests();
      }
    }, 10000);
    return () => clearInterval(interval);
  }, [pauseRefresh]);

  async function handleCancel(id: string) {
    if (!confirm("Are you sure you want to cancel this request?")) {
      return;
    }

    // Pause auto-refresh and remove immediately
    setPauseRefresh(true);
    setRequests((prev) => prev.filter((r) => r.id !== id));

    // Make API call in background
    const response = await cancelAccessRequest(id);
    if (response.error) {
      // Refetch if failed
      fetchRequests();
    }
    setPauseRefresh(false);
  }

  const filteredRequests =
    filter === "all"
      ? requests
      : requests.filter((r) => r.status === filter);

  const filterOptions = ["all", "pending", "approved", "rejected", "revoked"];

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-slate-900">My Requests</h1>
            <p className="text-slate-600">Track your access requests</p>
          </div>
          <Button asChild>
            <Link href="/requests/new">New Request</Link>
          </Button>
        </div>

        <div>
          <div className="flex gap-2 mb-4">
            {filterOptions.map((s) => (
              <Button
                key={s}
                variant={filter === s ? "secondary" : "ghost"}
                size="sm"
                onClick={() => setFilter(s)}
              >
                {s.charAt(0).toUpperCase() + s.slice(1)}
              </Button>
            ))}
          </div>

          {loading ? (
            <RequestsLoadingSkeleton />
          ) : filteredRequests.length === 0 ? (
            <div className="text-center py-8 text-slate-500">
              No requests found
            </div>
          ) : (
            <div className="space-y-4">
              {filteredRequests.map((request) => (
                <Card
                  key={request.id}
                  className="hover:bg-slate-50/50 transition-colors"
                >
                  <CardContent className="p-4">
                    <div className="flex items-start justify-between">
                      <div className="flex-1">
                        <div className="flex items-center gap-3">
                          <h3 className="font-medium text-slate-900">
                            {request.role?.application?.name || "Unknown Application"}
                          </h3>
                          <StatusBadge status={request.status} />
                        </div>
                        <p className="text-sm text-slate-600 mt-1">
                          Role: <span className="text-indigo-600">{request.role?.name || "Unknown"}</span>
                        </p>
                      </div>
                      <div className="text-right text-sm text-slate-500">
                        <div>
                          Requested: {new Date(request.requested_at || request.created_at).toLocaleDateString()}
                        </div>
                        {request.expires_at && (
                          <div>
                            Expires: {new Date(request.expires_at).toLocaleDateString()}
                          </div>
                        )}
                      </div>
                    </div>

                    {request.justification && (
                      <div className="mt-3 text-sm text-slate-700">
                        <span className="font-medium">Justification:</span> {request.justification}
                      </div>
                    )}

                    {request.status === "pending" && (
                      <div className="mt-3 p-3 bg-slate-50 rounded-md">
                        <div className="flex items-center justify-between">
                          <div>
                            <span className="text-sm font-medium text-slate-700">Approval Progress</span>
                            <div className="mt-1">
                              <ApprovalProgress request={request} />
                            </div>
                          </div>
                          <Button
                            variant="ghost"
                            size="icon"
                            onClick={() => handleCancel(request.id)}
                            title="Cancel request"
                            className="text-slate-400 hover:text-red-600 hover:bg-red-50"
                          >
                            <X className="w-5 h-5" />
                          </Button>
                        </div>
                      </div>
                    )}

                    <RejectionDetails request={request} />

                    {request.status === "approved" && (
                      <div className="mt-3 p-3 bg-green-50 border border-green-100 rounded-md">
                        <div className="flex items-center gap-2">
                          <CheckCircle2 className="w-4 h-4 text-green-500" />
                          <span className="text-sm font-medium text-green-800">Access Granted</span>
                        </div>
                        <div className="text-xs text-green-600 mt-1">
                          <ApprovalProgress request={request} />
                        </div>
                      </div>
                    )}
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </div>
      </div>
    </ProtectedLayout>
  );
}
