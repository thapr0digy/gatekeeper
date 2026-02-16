"use client";

import { useEffect, useState } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { getAuditLogs } from "@/lib/api";
import { AuditLog, PaginatedResponse } from "@/lib/types";
import { Card, CardContent } from "@/components/ui/card";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";

function actionBadgeClassName(action: string): string {
  if (action.includes("create") || action.includes("approve")) {
    return "bg-green-100 text-green-800 border-transparent hover:bg-green-100";
  }
  if (
    action.includes("delete") ||
    action.includes("revoke") ||
    action.includes("cancel") ||
    action.includes("reject")
  ) {
    return "bg-red-100 text-red-800 border-transparent hover:bg-red-100";
  }
  return "bg-indigo-100 text-indigo-800 border-transparent hover:bg-indigo-100";
}

function LoadingSkeleton() {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Timestamp</TableHead>
          <TableHead>User</TableHead>
          <TableHead>Action</TableHead>
          <TableHead>Resource</TableHead>
          <TableHead>Details</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {Array.from({ length: 5 }).map((_, i) => (
          <TableRow key={i}>
            <TableCell>
              <Skeleton className="h-4 w-36" />
            </TableCell>
            <TableCell>
              <Skeleton className="h-4 w-44" />
            </TableCell>
            <TableCell>
              <Skeleton className="h-5 w-20 rounded-md" />
            </TableCell>
            <TableCell>
              <Skeleton className="h-4 w-32" />
            </TableCell>
            <TableCell>
              <Skeleton className="h-4 w-48" />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}

export default function AuditPage() {
  const { user: currentUser } = useAuth();
  const [logsData, setLogsData] = useState<PaginatedResponse<AuditLog> | null>(
    null
  );
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);

  useEffect(() => {
    async function fetchLogs() {
      setLoading(true);
      const response = await getAuditLogs(page, 10);
      if (response.data) {
        setLogsData(response.data);
      }
      setLoading(false);
    }
    fetchLogs();
  }, [page]);

  const totalPages = logsData
    ? Math.ceil(logsData.total / logsData.per_page)
    : 0;

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Audit Log
          </h1>
          <p className="text-sm text-slate-500">
            {currentUser?.is_admin
              ? "Track all access control changes and activities"
              : "Track your access request activity"}
          </p>
        </div>

        <Card>
          <CardContent className="p-0">
            {loading ? (
              <LoadingSkeleton />
            ) : !logsData?.data || logsData.data.length === 0 ? (
              <div className="text-center py-12 text-slate-500">
                No audit logs found
              </div>
            ) : (
              <>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Timestamp</TableHead>
                      <TableHead>User</TableHead>
                      <TableHead>Action</TableHead>
                      <TableHead>Resource</TableHead>
                      <TableHead>Details</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {logsData.data.map((log) => (
                      <TableRow key={log.id}>
                        <TableCell className="font-mono text-xs text-slate-500 whitespace-nowrap">
                          {new Date(log.created_at).toLocaleString()}
                        </TableCell>
                        <TableCell className="text-sm text-slate-900">
                          {log.user?.email || log.user_id}
                        </TableCell>
                        <TableCell>
                          <Badge className={actionBadgeClassName(log.action)}>
                            {log.action}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-sm text-slate-500">
                          {log.resource_type}
                          {log.resource_id ? (
                            <>
                              :
                              <span className="font-mono">
                                {log.resource_id.slice(0, 8)}...
                              </span>
                            </>
                          ) : (
                            ""
                          )}
                        </TableCell>
                        <TableCell className="text-sm text-slate-500 max-w-xs truncate">
                          {log.metadata
                            ? JSON.stringify(log.metadata)
                            : "-"}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>

                {totalPages > 1 && (
                  <div className="flex items-center justify-between border-t px-4 py-3">
                    <p className="text-sm text-slate-500">
                      Page {page} of {totalPages}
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
                        onClick={() =>
                          setPage((p) => Math.min(totalPages, p + 1))
                        }
                        disabled={page === totalPages}
                      >
                        Next
                      </Button>
                    </div>
                  </div>
                )}
              </>
            )}
          </CardContent>
        </Card>
      </div>
    </ProtectedLayout>
  );
}
