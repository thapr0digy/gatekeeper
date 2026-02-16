"use client";

import { useEffect, useState } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import {
  getPendingApprovals,
  approveAccessRequest,
  denyAccessRequest,
} from "@/lib/api";
import { AccessRequest } from "@/lib/types";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Skeleton } from "@/components/ui/skeleton";
import { Separator } from "@/components/ui/separator";
import { CheckCircle } from "lucide-react";

function getInitials(firstName?: string, lastName?: string, email?: string): string {
  if (firstName && lastName) {
    return `${firstName[0]}${lastName[0]}`.toUpperCase();
  }
  if (email) {
    return email[0].toUpperCase();
  }
  return "?";
}

function ApprovalTypeBadge({ request, currentUserId }: { request: AccessRequest; currentUserId: string }) {
  const isManager = request.requester?.manager_id === currentUserId;
  const isOwner = request.role?.application?.owner_ids?.includes(currentUserId);

  return (
    <div className="flex gap-2">
      {isManager && request.manager_status === "pending" && (
        <Badge className="bg-indigo-100 text-indigo-800 border-transparent hover:bg-indigo-100">
          Manager Approval
        </Badge>
      )}
      {isOwner && request.owner_status === "pending" && (
        <Badge className="bg-orange-100 text-orange-800 border-transparent hover:bg-orange-100">
          System Owner Approval
        </Badge>
      )}
    </div>
  );
}

function ApprovalProgress({ request }: { request: AccessRequest }) {
  const needsManager = request.requester?.manager_id != null;
  const needsOwner = request.role?.application?.owner_ids != null && request.role?.application?.owner_ids.length > 0;

  if (!needsManager && !needsOwner) {
    return <span className="text-xs text-slate-500">Admin approval only</span>;
  }

  return (
    <div className="flex gap-4 text-xs">
      {needsManager && (
        <div className="flex items-center gap-1">
          {request.manager_status === "approved" ? (
            <span className="text-green-600">Manager approved</span>
          ) : request.manager_status === "rejected" ? (
            <span className="text-red-600">Manager rejected</span>
          ) : (
            <span className="text-slate-500">Awaiting manager</span>
          )}
        </div>
      )}
      {needsOwner && (
        <div className="flex items-center gap-1">
          {request.owner_status === "approved" ? (
            <span className="text-green-600">Owner approved</span>
          ) : request.owner_status === "rejected" ? (
            <span className="text-red-600">Owner rejected</span>
          ) : (
            <span className="text-slate-500">Awaiting owner</span>
          )}
        </div>
      )}
    </div>
  );
}

function ApprovalCardSkeleton() {
  return (
    <Card>
      <CardContent className="p-6">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-3">
            <Skeleton className="h-10 w-10 rounded-full" />
            <div className="space-y-2">
              <Skeleton className="h-4 w-32" />
              <Skeleton className="h-3 w-48" />
            </div>
          </div>
          <Skeleton className="h-3 w-20" />
        </div>
        <div className="mt-4">
          <Skeleton className="h-20 w-full rounded-md" />
        </div>
        <div className="mt-3">
          <Skeleton className="h-3 w-3/4" />
        </div>
        <div className="mt-4 flex gap-2">
          <Skeleton className="h-9 w-24" />
          <Skeleton className="h-9 w-20" />
        </div>
      </CardContent>
    </Card>
  );
}

export default function ApprovalsPage() {
  const { user } = useAuth();
  const [requests, setRequests] = useState<AccessRequest[]>([]);
  const [loading, setLoading] = useState(true);
  const [processing, setProcessing] = useState<string | null>(null);

  const fetchApprovals = async () => {
    const response = await getPendingApprovals();
    if (response.data) {
      setRequests(response.data);
    }
    setLoading(false);
  };

  useEffect(() => {
    fetchApprovals();

    // Auto-refresh every 30 seconds
    const interval = setInterval(fetchApprovals, 30000);
    return () => clearInterval(interval);
  }, []);

  const handleApprove = async (id: string) => {
    setProcessing(id);
    const response = await approveAccessRequest(id);
    if (!response.error) {
      // Re-fetch to get updated state (request may still be pending other approval)
      fetchApprovals();
    }
    setProcessing(null);
  };

  const handleDeny = async (id: string) => {
    if (!confirm("Are you sure you want to deny this request?")) {
      return;
    }

    setProcessing(id);
    const response = await denyAccessRequest(id, "Request denied");
    if (!response.error) {
      setRequests((prev) => prev.filter((r) => r.id !== id));
    }
    setProcessing(null);
  };

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <div className="flex items-center gap-3">
            <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
              Pending Approvals
            </h1>
            {!loading && (
              <Badge variant="secondary">{requests.length}</Badge>
            )}
          </div>
          <p className="text-sm text-slate-500 mt-1">
            Review and approve access requests from your team
          </p>
        </div>

        <Separator />

        {loading ? (
          <div className="space-y-4">
            <ApprovalCardSkeleton />
            <ApprovalCardSkeleton />
            <ApprovalCardSkeleton />
          </div>
        ) : requests.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-16 text-center">
            <CheckCircle className="h-12 w-12 text-slate-300" />
            <h3 className="mt-4 text-lg font-medium text-slate-900">
              No pending approvals
            </h3>
            <p className="mt-1 text-sm text-slate-500">
              You are all caught up. New requests will appear here.
            </p>
          </div>
        ) : (
          <div className="space-y-4">
            {requests.map((request) => (
              <Card key={request.id}>
                <CardContent className="p-6">
                  <div className="flex items-start justify-between">
                    <div className="flex items-center gap-3">
                      <Avatar>
                        <AvatarFallback className="bg-indigo-100 text-indigo-700 font-medium">
                          {getInitials(
                            request.requester?.first_name,
                            request.requester?.last_name,
                            request.requester?.email
                          )}
                        </AvatarFallback>
                      </Avatar>
                      <div>
                        <div className="flex items-center gap-2">
                          <span className="font-medium text-slate-900">
                            {request.requester?.first_name
                              ? `${request.requester.first_name} ${request.requester.last_name}`
                              : request.requester?.email}
                          </span>
                          {user && <ApprovalTypeBadge request={request} currentUserId={user.id} />}
                        </div>
                        <p className="text-sm text-slate-500">
                          {request.requester?.email}
                          {request.requester?.department &&
                            ` \u00B7 ${request.requester.department}`}
                        </p>
                      </div>
                    </div>
                    <span className="text-sm text-slate-500">
                      {new Date(request.requested_at || request.created_at).toLocaleDateString()}
                    </span>
                  </div>

                  <div className="mt-4 rounded-md bg-slate-50 p-3">
                    <div className="flex items-center gap-2 text-sm">
                      <span className="font-medium text-slate-700">Requesting:</span>
                      <span className="font-medium text-indigo-600">
                        {request.role?.name}
                      </span>
                      <span className="text-slate-400">on</span>
                      <span className="text-slate-900">{request.role?.application?.name}</span>
                    </div>
                    {request.expires_at && (
                      <div className="text-sm text-slate-500 mt-1">
                        Expires:{" "}
                        {new Date(request.expires_at).toLocaleDateString()}
                      </div>
                    )}
                    <div className="mt-2">
                      <ApprovalProgress request={request} />
                    </div>
                  </div>

                  <div className="mt-3">
                    <p className="text-sm text-slate-700">
                      <span className="font-medium">Justification:</span>{" "}
                      {request.justification}
                    </p>
                  </div>

                  <div className="mt-4 flex gap-2">
                    <Button
                      variant="default"
                      size="sm"
                      onClick={() => handleApprove(request.id)}
                      disabled={processing === request.id}
                    >
                      {processing === request.id ? "..." : "Approve"}
                    </Button>
                    <Button
                      variant="destructive"
                      size="sm"
                      onClick={() => handleDeny(request.id)}
                      disabled={processing === request.id}
                    >
                      {processing === request.id ? "..." : "Deny"}
                    </Button>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </div>
    </ProtectedLayout>
  );
}
