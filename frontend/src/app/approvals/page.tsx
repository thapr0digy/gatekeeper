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

function ApprovalTypeBadge({ request, currentUserId }: { request: AccessRequest; currentUserId: string }) {
  const isManager = request.requester?.manager_id === currentUserId;
  const isOwner = request.role?.application?.owner_ids?.includes(currentUserId);

  return (
    <div className="flex gap-2">
      {isManager && request.manager_status === "pending" && (
        <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
          Manager Approval
        </span>
      )}
      {isOwner && request.owner_status === "pending" && (
        <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-orange-100 text-orange-800">
          System Owner Approval
        </span>
      )}
    </div>
  );
}

function ApprovalProgress({ request }: { request: AccessRequest }) {
  const needsManager = request.requester?.manager_id != null;
  const needsOwner = request.role?.application?.owner_ids != null && request.role?.application?.owner_ids.length > 0;

  if (!needsManager && !needsOwner) {
    return <span className="text-xs text-gray-500">Admin approval only</span>;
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
            <span className="text-gray-500">Awaiting manager</span>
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
            <span className="text-gray-500">Awaiting owner</span>
          )}
        </div>
      )}
    </div>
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
          <h1 className="text-2xl font-bold text-gray-900">Pending Approvals</h1>
          <p className="text-gray-600">Review and approve access requests</p>
        </div>

        <div className="card">
          {loading ? (
            <div className="text-center py-8">
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            </div>
          ) : requests.length === 0 ? (
            <div className="text-center py-8 text-gray-500">
              No pending approvals
            </div>
          ) : (
            <div className="space-y-4">
              {requests.map((request) => (
                <div
                  key={request.id}
                  className="border border-gray-200 rounded-lg p-4"
                >
                  <div className="flex items-start justify-between">
                    <div>
                      <div className="flex items-center gap-3">
                        <h3 className="font-medium text-gray-900">
                          {request.requester?.first_name
                            ? `${request.requester.first_name} ${request.requester.last_name}`
                            : request.requester?.email}
                        </h3>
                        {user && <ApprovalTypeBadge request={request} currentUserId={user.id} />}
                      </div>
                      <p className="text-sm text-gray-600">
                        {request.requester?.email}
                        {request.requester?.department &&
                          ` • ${request.requester.department}`}
                      </p>
                    </div>
                    <div className="text-right text-sm text-gray-500">
                      {new Date(request.requested_at || request.created_at).toLocaleDateString()}
                    </div>
                  </div>

                  <div className="mt-3 p-3 bg-gray-50 rounded-md">
                    <div className="flex items-center gap-2 text-sm">
                      <span className="font-medium">Requesting:</span>
                      <span className="text-blue-600">
                        {request.role?.name}
                      </span>
                      <span className="text-gray-400">on</span>
                      <span>{request.role?.application?.name}</span>
                    </div>
                    {request.expires_at && (
                      <div className="text-sm text-gray-500 mt-1">
                        Expires:{" "}
                        {new Date(request.expires_at).toLocaleDateString()}
                      </div>
                    )}
                    <div className="mt-2">
                      <ApprovalProgress request={request} />
                    </div>
                  </div>

                  <div className="mt-3">
                    <p className="text-sm text-gray-700">
                      <span className="font-medium">Justification:</span>{" "}
                      {request.justification}
                    </p>
                  </div>

                  <div className="mt-4 flex gap-2">
                    <button
                      onClick={() => handleApprove(request.id)}
                      disabled={processing === request.id}
                      className="btn-success"
                    >
                      {processing === request.id ? "..." : "Approve"}
                    </button>
                    <button
                      onClick={() => handleDeny(request.id)}
                      disabled={processing === request.id}
                      className="btn-danger"
                    >
                      {processing === request.id ? "..." : "Deny"}
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </ProtectedLayout>
  );
}
