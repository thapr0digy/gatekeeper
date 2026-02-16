"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Search } from "lucide-react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getUsers } from "@/lib/api";
import { User, PaginatedResponse } from "@/lib/types";
import { ViewToggle, UserHierarchyView } from "@/components/users";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";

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
            <h1 className="text-2xl font-semibold tracking-tight text-slate-900">Users</h1>
            <p className="text-sm text-slate-500">Manage user accounts and permissions</p>
          </div>
          <ViewToggle view={view} onViewChange={setView} />
        </div>

        <div className="space-y-4">
          <div className="relative max-w-md">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-slate-400" />
            <Input
              type="text"
              placeholder="Search users..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="pl-9"
            />
          </div>

          {loading ? (
            <div className="space-y-3">
              {Array.from({ length: 5 }).map((_, i) => (
                <div key={i} className="flex items-center gap-4 px-4 py-3">
                  <Skeleton className="h-9 w-9 rounded-full" />
                  <div className="space-y-2 flex-1">
                    <Skeleton className="h-4 w-48" />
                    <Skeleton className="h-3 w-32" />
                  </div>
                  <Skeleton className="h-3 w-24" />
                  <Skeleton className="h-3 w-24" />
                </div>
              ))}
            </div>
          ) : view === "hierarchy" ? (
            <UserHierarchyView users={usersData?.data || []} searchQuery={search} />
          ) : (
            <>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs uppercase text-slate-500">Name</TableHead>
                    <TableHead className="text-xs uppercase text-slate-500">Title</TableHead>
                    <TableHead className="text-xs uppercase text-slate-500">Department</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filteredUsers.map((user) => (
                    <TableRow
                      key={user.id}
                      className="cursor-pointer"
                      onClick={() => handleUserClick(user.id)}
                    >
                      <TableCell>
                        <div className="flex items-center gap-3">
                          <Avatar className="h-9 w-9">
                            <AvatarFallback className="bg-indigo-100 text-indigo-700 text-xs font-medium">
                              {user.first_name?.[0]}{user.last_name?.[0]}
                            </AvatarFallback>
                          </Avatar>
                          <div className="min-w-0">
                            <div className="flex items-center gap-2">
                              <p className="font-medium text-slate-900 truncate">
                                {user.first_name ? `${user.first_name} ${user.last_name}` : user.email}
                              </p>
                              {user.is_admin && (
                                <Badge className="bg-purple-100 text-purple-800 border-purple-200 hover:bg-purple-100">
                                  Admin
                                </Badge>
                              )}
                            </div>
                            <p className="text-sm text-slate-500 truncate">{user.email}</p>
                          </div>
                        </div>
                      </TableCell>
                      <TableCell className="text-sm text-slate-500">
                        {user.job_title || "-"}
                      </TableCell>
                      <TableCell className="text-sm text-slate-500">
                        {user.department || "-"}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>

              {totalPages > 1 && (
                <div className="flex items-center justify-between pt-2">
                  <p className="text-sm text-slate-500">
                    Showing {(page - 1) * 20 + 1} to{" "}
                    {Math.min(page * 20, usersData?.total || 0)} of{" "}
                    {usersData?.total} users
                  </p>
                  <div className="flex gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => setPage((p) => Math.max(1, p - 1))}
                      disabled={page === 1}
                    >
                      Previous
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                      disabled={page === totalPages}
                    >
                      Next
                    </Button>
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
