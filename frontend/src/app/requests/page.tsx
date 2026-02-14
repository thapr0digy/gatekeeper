"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ProtectedLayout } from "@/components/protected-layout";
import { getMyAccessRequests, cancelAccessRequest } from "@/lib/api";
import { AccessRequest } from "@/lib/types";

function StatusBadge({ status }: { status: AccessRequest["status"] }) {
  const classes: Record<string, string> = {
    pending: "badge-pending",
    approved: "badge-approved",
    rejected: "badge-denied",
    revoked: "badge-revoked",
    expired: "badge-revoked",
  };

  return <span className={classes[status] || "badge-pending"}>{status}</span>;
}

function ApprovalProgress({ request }: { request: AccessRequest }) {
  const needsManager = request.requester?.manager_id != null;
  const needsOwner = request.role?.application?.owner_ids != null && request.role?.application?.owner_ids.length > 0;

  if (!needsManager && !needsOwner) {
    return <span className="text-xs text-gray-500">Admin approval only</span>;
  }

  return (
    <div className="flex flex-col gap-1 text-xs">
      {needsManager && (
        <div className="flex items-center gap-1">
          <span className="text-gray-500">Manager:</span>
          {request.manager_status === "approved" ? (
            <span className="text-green-600 font-medium">Approved</span>
          ) : request.manager_status === "rejected" ? (
            <span className="text-red-600 font-medium">Rejected</span>
          ) : (
            <span className="text-yellow-600">Pending</span>
          )}
        </div>
      )}
      {needsOwner && (
        <div className="flex items-center gap-1">
          <span className="text-gray-500">Owner:</span>
          {request.owner_status === "approved" ? (
            <span className="text-green-600 font-medium">Approved</span>
          ) : request.owner_status === "rejected" ? (
            <span className="text-red-600 font-medium">Rejected</span>
          ) : (
            <span className="text-yellow-600">Pending</span>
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
        <svg className="w-4 h-4 text-red-500 mt-0.5 flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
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

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">My Requests</h1>
            <p className="text-gray-600">Track your access requests</p>
          </div>
          <Link href="/requests/new" className="btn-primary">
            New Request
          </Link>
        </div>

        <div className="card">
          <div className="flex gap-2 mb-4">
            {["all", "pending", "approved", "rejected", "revoked"].map((s) => (
              <button
                key={s}
                onClick={() => setFilter(s)}
                className={`px-3 py-1 rounded-full text-sm ${
                  filter === s
                    ? "bg-blue-100 text-blue-800"
                    : "bg-gray-100 text-gray-600 hover:bg-gray-200"
                }`}
              >
                {s.charAt(0).toUpperCase() + s.slice(1)}
              </button>
            ))}
          </div>

          {loading ? (
            <div className="text-center py-8">
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            </div>
          ) : filteredRequests.length === 0 ? (
            <div className="text-center py-8 text-gray-500">
              No requests found
            </div>
          ) : (
            <div className="space-y-4">
              {filteredRequests.map((request) => (
                <div
                  key={request.id}
                  className="border border-gray-200 rounded-lg p-4 hover:bg-gray-50"
                >
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      <div className="flex items-center gap-3">
                        <h3 className="font-medium text-gray-900">
                          {request.role?.application?.name || "Unknown Application"}
                        </h3>
                        <StatusBadge status={request.status} />
                      </div>
                      <p className="text-sm text-gray-600 mt-1">
                        Role: <span className="text-blue-600">{request.role?.name || "Unknown"}</span>
                      </p>
                    </div>
                    <div className="text-right text-sm text-gray-500">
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
                    <div className="mt-3 text-sm text-gray-700">
                      <span className="font-medium">Justification:</span> {request.justification}
                    </div>
                  )}

                  {request.status === "pending" && (
                    <div className="mt-3 p-3 bg-gray-50 rounded-md">
                      <div className="flex items-center justify-between">
                        <div>
                          <span className="text-sm font-medium text-gray-700">Approval Progress</span>
                          <div className="mt-1">
                            <ApprovalProgress request={request} />
                          </div>
                        </div>
                        <button
                          onClick={() => handleCancel(request.id)}
                          className="p-1.5 rounded-full text-gray-400 hover:text-red-600 hover:bg-red-50 transition-colors"
                          title="Cancel request"
                        >
                          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                          </svg>
                        </button>
                      </div>
                    </div>
                  )}

                  <RejectionDetails request={request} />

                  {request.status === "approved" && (
                    <div className="mt-3 p-3 bg-green-50 border border-green-100 rounded-md">
                      <div className="flex items-center gap-2">
                        <svg className="w-4 h-4 text-green-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                        </svg>
                        <span className="text-sm font-medium text-green-800">Access Granted</span>
                      </div>
                      <div className="text-xs text-green-600 mt-1">
                        <ApprovalProgress request={request} />
                      </div>
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </ProtectedLayout>
  );
}
