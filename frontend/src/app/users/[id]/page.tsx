"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { ProtectedLayout } from "@/components/protected-layout";
import { getUser, getDirectReports, getUserRoles } from "@/lib/api";
import { User, Role } from "@/lib/types";

export default function UserProfilePage() {
  const params = useParams();
  const userId = params.id as string;

  const [user, setUser] = useState<User | null>(null);
  const [manager, setManager] = useState<User | null>(null);
  const [directReports, setDirectReports] = useState<User[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);


  useEffect(() => {
    async function fetchUserData() {
      setLoading(true);
      setError(null);

      // Fetch user details
      const userResponse = await getUser(userId);
      if (userResponse.error) {
        setError(userResponse.error);
        setLoading(false);
        return;
      }
      if (userResponse.data) {
        setUser(userResponse.data);

        // Fetch manager if exists
        if (userResponse.data.manager_id) {
          const managerResponse = await getUser(userResponse.data.manager_id);
          if (managerResponse.data) {
            setManager(managerResponse.data);
          }
        }
      }

      // Fetch direct reports
      const reportsResponse = await getDirectReports(userId);
      if (reportsResponse.data) {
        setDirectReports(reportsResponse.data);
      }

      // Fetch user roles
      const rolesResponse = await getUserRoles(userId);
      if (rolesResponse.data) {
        setRoles(rolesResponse.data);
      }

      setLoading(false);
    }

    if (userId) {
      fetchUserData();
    }
  }, [userId]);

  if (loading) {
    return (
      <ProtectedLayout>
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        </div>
      </ProtectedLayout>
    );
  }

  if (error || !user) {
    return (
      <ProtectedLayout>
        <div className="space-y-6">
          <div className="card text-center py-8">
            <p className="text-red-600">{error || "User not found"}</p>
            <Link href="/users" className="btn-secondary mt-4 inline-block">
              Back to Users
            </Link>
          </div>
        </div>
      </ProtectedLayout>
    );
  }

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        {/* Header */}
        <div className="flex items-center gap-4">
          <Link
            href="/users"
            className="text-gray-500 hover:text-gray-700"
          >
            <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 19l-7-7 7-7" />
            </svg>
          </Link>
          <div>
            <h1 className="text-2xl font-bold text-gray-900">
              {user.first_name ? `${user.first_name} ${user.last_name}` : user.email}
            </h1>
            <p className="text-gray-600">{user.job_title || "No job title"}</p>
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* User Info Card */}
          <div className="lg:col-span-2 card">
            <h2 className="text-lg font-semibold text-gray-900 mb-4">User Information</h2>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <p className="text-sm text-gray-500">Email</p>
                <p className="font-medium">{user.email}</p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Department</p>
                <p className="font-medium">{user.department || "-"}</p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Job Title</p>
                <p className="font-medium">{user.job_title || "-"}</p>
              </div>
              <div>
                <p className="text-sm text-gray-500">GitHub Username</p>
                <p className="font-medium">{user.github_username || "-"}</p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Status</p>
                <span
                  className={`badge ${
                    user.is_active
                      ? "bg-green-100 text-green-800"
                      : "bg-red-100 text-red-800"
                  }`}
                >
                  {user.is_active ? "Active" : "Inactive"}
                </span>
              </div>
              <div>
                <p className="text-sm text-gray-500">Role</p>
                {user.is_admin ? (
                  <span className="badge bg-purple-100 text-purple-800">Admin</span>
                ) : (
                  <span className="text-gray-600">Standard User</span>
                )}
              </div>
            </div>

            {/* Manager Section */}
            {manager && (
              <div className="mt-6 pt-6 border-t border-gray-200">
                <h3 className="text-sm font-medium text-gray-500 mb-2">Reports To</h3>
                <Link
                  href={`/users/${manager.id}`}
                  className="flex items-center gap-3 p-3 rounded-lg hover:bg-gray-50 transition-colors"
                >
                  <div className="w-10 h-10 rounded-full bg-blue-100 flex items-center justify-center text-sm font-medium text-blue-600">
                    {manager.first_name?.[0]}{manager.last_name?.[0]}
                  </div>
                  <div>
                    <p className="font-medium text-gray-900">
                      {manager.first_name} {manager.last_name}
                    </p>
                    <p className="text-sm text-gray-500">{manager.job_title || manager.email}</p>
                  </div>
                </Link>
              </div>
            )}
          </div>

          {/* Sidebar */}
          <div className="space-y-6">
            {/* Direct Reports Card */}
            <div className="card">
              <h2 className="text-lg font-semibold text-gray-900 mb-4">
                Direct Reports ({directReports.length})
              </h2>
              {directReports.length === 0 ? (
                <p className="text-gray-500 text-sm">No direct reports</p>
              ) : (
                <div className="space-y-2">
                  {directReports.map((report) => (
                    <Link
                      key={report.id}
                      href={`/users/${report.id}`}
                      className="flex items-center gap-3 p-2 rounded-lg hover:bg-gray-50 transition-colors"
                    >
                      <div className="w-8 h-8 rounded-full bg-gray-200 flex items-center justify-center text-xs font-medium text-gray-600">
                        {report.first_name?.[0]}{report.last_name?.[0]}
                      </div>
                      <div className="min-w-0 flex-1">
                        <p className="font-medium text-gray-900 text-sm truncate">
                          {report.first_name} {report.last_name}
                        </p>
                        <p className="text-xs text-gray-500 truncate">
                          {report.job_title || report.email}
                        </p>
                      </div>
                    </Link>
                  ))}
                </div>
              )}
            </div>

            {/* Timestamps */}
            <div className="card">
              <h2 className="text-lg font-semibold text-gray-900 mb-4">Activity</h2>
              <div className="space-y-3 text-sm">
                <div>
                  <p className="text-gray-500">Created</p>
                  <p className="font-medium">
                    {new Date(user.created_at).toLocaleDateString("en-US", {
                      year: "numeric",
                      month: "long",
                      day: "numeric",
                    }) + " " + new Date(user.created_at).toLocaleTimeString("en-US", {
                      hour: "2-digit",
                      minute: "2-digit",
                      second: "2-digit",
                      hour12: true,
                    })}
                  </p>
                </div>
                <div>
                  <p className="text-gray-500">Last Updated</p>
                  <p className="font-medium">
                    {new Date(user.updated_at).toLocaleDateString("en-US", {
                      year: "numeric",
                      month: "long",
                      day: "numeric",
                    }) + " " + new Date(user.updated_at).toLocaleTimeString("en-US", {
                      hour: "2-digit",
                      minute: "2-digit",
                      second: "2-digit",
                      hour12: true,
                    })}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Assigned Roles Card */}
        <div className="card">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            Assigned Roles ({roles.length})
          </h2>
          {roles.length === 0 ? (
            <p className="text-gray-500">No roles assigned to this user</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="min-w-full divide-y divide-gray-200">
                <thead>
                  <tr>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Role
                    </th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Application
                    </th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Status
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-200">
                  {roles.map((role) => (
                    <tr key={role.id} className="hover:bg-gray-50">
                      <td className="px-4 py-3">
                        <div>
                          <p className="font-medium text-gray-900">{role.name}</p>
                          {role.description && (
                            <p className="text-sm text-gray-500">{role.description}</p>
                          )}
                        </div>
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-500">
                        {role.application?.name || "-"}
                      </td>
                      <td className="px-4 py-3">
                        <span
                          className={`badge ${
                            role.is_active
                              ? "bg-green-100 text-green-800"
                              : "bg-gray-100 text-gray-800"
                          }`}
                        >
                          {role.is_active ? "Active" : "Inactive"}
                        </span>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </ProtectedLayout>
  );
}
