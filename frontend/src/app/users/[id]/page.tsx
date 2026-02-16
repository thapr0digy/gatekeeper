"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getUser, getDirectReports, getUserRoles } from "@/lib/api";
import { User, Role } from "@/lib/types";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Separator } from "@/components/ui/separator";
import {
  Card,
  CardHeader,
  CardContent,
  CardTitle,
} from "@/components/ui/card";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";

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
        <div className="space-y-6">
          <div className="flex items-center gap-4">
            <Skeleton className="h-9 w-9 rounded-md" />
            <div className="space-y-2">
              <Skeleton className="h-7 w-48" />
              <Skeleton className="h-4 w-32" />
            </div>
          </div>
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <div className="lg:col-span-2">
              <Skeleton className="h-64 w-full rounded-lg" />
            </div>
            <div className="space-y-6">
              <Skeleton className="h-40 w-full rounded-lg" />
              <Skeleton className="h-32 w-full rounded-lg" />
            </div>
          </div>
        </div>
      </ProtectedLayout>
    );
  }

  if (error || !user) {
    return (
      <ProtectedLayout>
        <div className="space-y-6">
          <Card className="text-center py-8">
            <CardContent>
              <p className="text-red-600">{error || "User not found"}</p>
              <Button variant="outline" className="mt-4" asChild>
                <Link href="/users">Back to Users</Link>
              </Button>
            </CardContent>
          </Card>
        </div>
      </ProtectedLayout>
    );
  }

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        {/* Breadcrumb Header */}
        <div className="flex items-center gap-3">
          <Button variant="ghost" size="icon" asChild>
            <Link href="/users">
              <ArrowLeft className="h-5 w-5" />
            </Link>
          </Button>
          <div>
            <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
              {user.first_name ? `${user.first_name} ${user.last_name}` : user.email}
            </h1>
            <p className="text-sm text-slate-500">{user.job_title || "No job title"}</p>
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* Profile Card */}
          <Card className="lg:col-span-2">
            <CardHeader>
              <CardTitle className="text-lg font-semibold text-slate-900">User Information</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="flex items-start gap-5 mb-6">
                <Avatar className="h-16 w-16">
                  <AvatarFallback className="bg-indigo-100 text-indigo-700 text-lg font-semibold">
                    {user.first_name?.[0]}{user.last_name?.[0]}
                  </AvatarFallback>
                </Avatar>
                <div className="space-y-1">
                  <p className="text-lg font-semibold text-slate-900">
                    {user.first_name ? `${user.first_name} ${user.last_name}` : user.email}
                  </p>
                  <p className="text-sm text-slate-500">{user.email}</p>
                  <div className="flex items-center gap-2 pt-1">
                    <Badge className={
                      user.is_active
                        ? "bg-green-100 text-green-800 border-green-200 hover:bg-green-100"
                        : "bg-red-100 text-red-800 border-red-200 hover:bg-red-100"
                    }>
                      {user.is_active ? "Active" : "Inactive"}
                    </Badge>
                    {user.is_admin && (
                      <Badge className="bg-purple-100 text-purple-800 border-purple-200 hover:bg-purple-100">
                        Admin
                      </Badge>
                    )}
                  </div>
                </div>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <p className="text-sm text-slate-500">Department</p>
                  <p className="font-medium text-slate-900">{user.department || "-"}</p>
                </div>
                <div>
                  <p className="text-sm text-slate-500">Job Title</p>
                  <p className="font-medium text-slate-900">{user.job_title || "-"}</p>
                </div>
                <div>
                  <p className="text-sm text-slate-500">GitHub Username</p>
                  <p className="font-medium text-slate-900">{user.github_username || "-"}</p>
                </div>
              </div>

              {/* Manager Section */}
              {manager && (
                <>
                  <Separator className="my-6" />
                  <div>
                    <h3 className="text-sm font-medium text-slate-500 mb-3">Reports To</h3>
                    <Link
                      href={`/users/${manager.id}`}
                      className="flex items-center gap-3 p-3 rounded-lg hover:bg-slate-50 transition-colors"
                    >
                      <Avatar className="h-10 w-10">
                        <AvatarFallback className="bg-indigo-100 text-indigo-700 text-sm font-medium">
                          {manager.first_name?.[0]}{manager.last_name?.[0]}
                        </AvatarFallback>
                      </Avatar>
                      <div>
                        <p className="font-medium text-slate-900">
                          {manager.first_name} {manager.last_name}
                        </p>
                        <p className="text-sm text-slate-500">{manager.job_title || manager.email}</p>
                      </div>
                    </Link>
                  </div>
                </>
              )}
            </CardContent>
          </Card>

          {/* Sidebar */}
          <div className="space-y-6">
            {/* Direct Reports Card */}
            <Card>
              <CardHeader>
                <CardTitle className="text-lg font-semibold text-slate-900">
                  Direct Reports ({directReports.length})
                </CardTitle>
              </CardHeader>
              <CardContent>
                {directReports.length === 0 ? (
                  <p className="text-slate-500 text-sm">No direct reports</p>
                ) : (
                  <div className="space-y-2">
                    {directReports.map((report) => (
                      <Link
                        key={report.id}
                        href={`/users/${report.id}`}
                        className="flex items-center gap-3 p-2 rounded-lg hover:bg-slate-50 transition-colors"
                      >
                        <Avatar className="h-8 w-8">
                          <AvatarFallback className="bg-slate-100 text-slate-600 text-xs font-medium">
                            {report.first_name?.[0]}{report.last_name?.[0]}
                          </AvatarFallback>
                        </Avatar>
                        <div className="min-w-0 flex-1">
                          <p className="font-medium text-slate-900 text-sm truncate">
                            {report.first_name} {report.last_name}
                          </p>
                          <p className="text-xs text-slate-500 truncate">
                            {report.job_title || report.email}
                          </p>
                        </div>
                      </Link>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>

            {/* Activity Card */}
            <Card>
              <CardHeader>
                <CardTitle className="text-lg font-semibold text-slate-900">Activity</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-3 text-sm">
                  <div>
                    <p className="text-slate-500">Created</p>
                    <p className="font-medium text-slate-900 font-mono text-xs">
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
                    <p className="text-slate-500">Last Updated</p>
                    <p className="font-medium text-slate-900 font-mono text-xs">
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
              </CardContent>
            </Card>
          </div>
        </div>

        {/* Assigned Roles Card */}
        <Card>
          <CardHeader>
            <CardTitle className="text-lg font-semibold text-slate-900">
              Assigned Roles ({roles.length})
            </CardTitle>
          </CardHeader>
          <CardContent>
            {roles.length === 0 ? (
              <p className="text-slate-500">No roles assigned to this user</p>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs uppercase text-slate-500">Role</TableHead>
                    <TableHead className="text-xs uppercase text-slate-500">Application</TableHead>
                    <TableHead className="text-xs uppercase text-slate-500">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {roles.map((role) => (
                    <TableRow key={role.id}>
                      <TableCell>
                        <div>
                          <p className="font-medium text-slate-900">{role.name}</p>
                          {role.description && (
                            <p className="text-sm text-slate-500">{role.description}</p>
                          )}
                        </div>
                      </TableCell>
                      <TableCell className="text-sm text-slate-500">
                        {role.application?.name || "-"}
                      </TableCell>
                      <TableCell>
                        <Badge className={
                          role.is_active
                            ? "bg-green-100 text-green-800 border-green-200 hover:bg-green-100"
                            : "bg-slate-100 text-slate-800 border-slate-200 hover:bg-slate-100"
                        }>
                          {role.is_active ? "Active" : "Inactive"}
                        </Badge>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </CardContent>
        </Card>
      </div>
    </ProtectedLayout>
  );
}
