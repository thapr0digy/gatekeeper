"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { getMyAccessRequests, getPendingApprovals, getMyRoles } from "@/lib/api";
import { AccessRequest, Role } from "@/lib/types";

export default function DashboardPage() {
  const { user } = useAuth();
  const [myRequests, setMyRequests] = useState<AccessRequest[]>([]);
  const [pendingApprovals, setPendingApprovals] = useState<AccessRequest[]>([]);
  const [myRoles, setMyRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function fetchData() {
      const [requestsRes, approvalsRes, rolesRes] = await Promise.all([
        getMyAccessRequests(),
        getPendingApprovals(),
        getMyRoles(),
      ]);

      if (requestsRes.data) setMyRequests(requestsRes.data);
      if (approvalsRes.data) setPendingApprovals(approvalsRes.data);
      if (rolesRes.data) setMyRoles(rolesRes.data);
      setLoading(false);
    }
    fetchData();
  }, []);

  const pendingCount = myRequests.filter((r) => r.status === "pending").length;
  const approvedCount = myRequests.filter((r) => r.status === "approved").length;

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">
            Welcome, {user?.first_name ? `${user.first_name} ${user.last_name}` : user?.email}
          </h1>
          <p className="text-gray-600">
            Manage your access requests and approvals
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="card">
            <h3 className="text-lg font-medium text-gray-900">My Requests</h3>
            <p className="mt-2 text-3xl font-bold text-blue-600">
              {loading ? "..." : myRequests.length}
            </p>
            <p className="text-sm text-gray-500">
              {pendingCount} pending, {approvedCount} approved
            </p>
            <Link
              href="/requests"
              className="mt-4 inline-block text-sm text-blue-600 hover:text-blue-800"
            >
              View all →
            </Link>
          </div>

          <div className="card">
            <h3 className="text-lg font-medium text-gray-900">
              Pending Approvals
            </h3>
            <p className="mt-2 text-3xl font-bold text-yellow-600">
              {loading ? "..." : pendingApprovals.length}
            </p>
            <p className="text-sm text-gray-500">Requests awaiting your review</p>
            <Link
              href="/approvals"
              className="mt-4 inline-block text-sm text-blue-600 hover:text-blue-800"
            >
              Review now →
            </Link>
          </div>

          <div className="card">
            <h3 className="text-lg font-medium text-gray-900">Quick Actions</h3>
            <div className="mt-4 space-y-2">
              <Link
                href="/requests/new"
                className="block text-sm text-blue-600 hover:text-blue-800"
              >
                Request new access →
              </Link>
              <Link
                href="/applications"
                className="block text-sm text-blue-600 hover:text-blue-800"
              >
                Browse applications →
              </Link>
            </div>
          </div>
        </div>

        {/* My Current Access */}
        <div className="card">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-medium text-gray-900">My Access</h2>
            <Link
              href="/applications"
              className="text-sm text-blue-600 hover:text-blue-800"
            >
              Request more →
            </Link>
          </div>
          {loading ? (
            <div className="text-center py-4">
              <div className="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600 mx-auto"></div>
            </div>
          ) : myRoles.length === 0 ? (
            <p className="text-sm text-gray-500 py-4">
              You don&apos;t have any active role assignments.{" "}
              <Link href="/applications" className="text-blue-600 hover:text-blue-800">
                Browse applications
              </Link>{" "}
              to request access.
            </p>
          ) : (
            <div className="overflow-x-auto">
              <table className="min-w-full divide-y divide-gray-200">
                <thead>
                  <tr>
                    <th className="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Application
                    </th>
                    <th className="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Role
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-100">
                  {myRoles.map((role) => (
                    <tr key={role.id}>
                      <td className="px-4 py-3 text-sm text-gray-900">
                        {role.application?.name || "—"}
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-700">
                        {role.name}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        {pendingApprovals.length > 0 && (
          <div className="card">
            <h2 className="text-lg font-medium text-gray-900 mb-4">
              Recent Approval Requests
            </h2>
            <div className="space-y-3">
              {pendingApprovals.slice(0, 5).map((request) => (
                <div
                  key={request.id}
                  className="flex items-center justify-between py-2 border-b border-gray-100 last:border-0"
                >
                  <div>
                    <p className="font-medium text-gray-900">
                      {request.requester?.first_name
                        ? `${request.requester.first_name} ${request.requester.last_name}`
                        : request.requester?.email}
                    </p>
                    <p className="text-sm text-gray-500">
                      {request.role?.name} • {request.role?.application?.name}
                    </p>
                  </div>
                  <Link
                    href={`/approvals/${request.id}`}
                    className="btn-primary text-sm"
                  >
                    Review
                  </Link>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </ProtectedLayout>
  );
}
