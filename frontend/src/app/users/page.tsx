"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { ProtectedLayout } from "@/components/protected-layout";
import { getUsers } from "@/lib/api";
import { User, PaginatedResponse } from "@/lib/types";
import { ViewToggle, UserHierarchyView } from "@/components/users";

export default function UsersPage() {
  const router = useRouter();
  const [usersData, setUsersData] = useState<PaginatedResponse<User> | null>(
    null
  );
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [view, setView] = useState<"table" | "hierarchy">("table");


  useEffect(() => {
    async function fetchUsers() {
      setLoading(true);
      // For hierarchy view, fetch all users (larger page size)
      const perPage = view === "hierarchy" ? 1000 : 20;
      const response = await getUsers(page, perPage);
      if (response.data) {
        setUsersData(response.data);
      }
      setLoading(false);
    }
    fetchUsers();
  }, [page, view]);

  const filteredUsers =
    usersData?.data.filter(
      (u) =>
        `${u.first_name} ${u.last_name}`.toLowerCase().includes(search.toLowerCase()) ||
        u.email.toLowerCase().includes(search.toLowerCase())
    ) || [];

  const totalPages = usersData ? Math.ceil(usersData.total / usersData.per_page) : 0;

  const handleUserClick = (userId: string) => {
    router.push(`/users/${userId}`);
  };

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">Users</h1>
            <p className="text-gray-600">Manage user accounts and permissions</p>
          </div>
          <ViewToggle view={view} onViewChange={setView} />
        </div>

        <div className="card">
          <div className="mb-4">
            <input
              type="text"
              placeholder="Search users..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="input max-w-md"
            />
          </div>

          {loading ? (
            <div className="text-center py-8">
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            </div>
          ) : view === "hierarchy" ? (
            <UserHierarchyView users={usersData?.data || []} searchQuery={search} />
          ) : (
            <>
              <div className="overflow-x-auto">
                <table className="min-w-full divide-y divide-gray-200">
                  <thead>
                    <tr>
                      <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                        Name
                      </th>
                      <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                        Title
                      </th>
                      <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                        Department
                      </th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-gray-200">
                    {filteredUsers.map((user) => (
                      <tr
                        key={user.id}
                        className="hover:bg-gray-50 cursor-pointer"
                        onClick={() => handleUserClick(user.id)}
                      >
                        <td className="px-4 py-3">
                          <p className="font-medium text-gray-900">
                            {user.first_name ? `${user.first_name} ${user.last_name}` : user.email}
                          </p>
                        </td>
                        <td className="px-4 py-3 text-sm text-gray-500">
                          {user.job_title || "-"}
                        </td>
                        <td className="px-4 py-3 text-sm text-gray-500">
                          {user.department || "-"}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {totalPages > 1 && (
                <div className="mt-4 flex items-center justify-between">
                  <p className="text-sm text-gray-500">
                    Showing {(page - 1) * 20 + 1} to{" "}
                    {Math.min(page * 20, usersData?.total || 0)} of{" "}
                    {usersData?.total} users
                  </p>
                  <div className="flex gap-2">
                    <button
                      onClick={() => setPage((p) => Math.max(1, p - 1))}
                      disabled={page === 1}
                      className="btn-secondary text-sm disabled:opacity-50"
                    >
                      Previous
                    </button>
                    <button
                      onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                      disabled={page === totalPages}
                      className="btn-secondary text-sm disabled:opacity-50"
                    >
                      Next
                    </button>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </ProtectedLayout>
  );
}
