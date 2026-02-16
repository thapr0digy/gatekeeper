"use client";

import { useState } from "react";
import { ChevronRight } from "lucide-react";
import { User } from "@/lib/types";
import { useRouter } from "next/navigation";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";

interface UserNode {
  user: User;
  directReports: UserNode[];
}

interface OrganizationalUserRowProps {
  userNode: UserNode;
  indentLevel: number;
}

export function OrganizationalUserRow({ userNode, indentLevel }: OrganizationalUserRowProps) {
  const [expanded, setExpanded] = useState(true);
  const router = useRouter();
  const { user, directReports } = userNode;

  const hasDirectReports = directReports.length > 0;
  const paddingLeft = indentLevel * 32;

  const handleUserClick = () => {
    router.push(`/users/${user.id}`);
  };

  const countAllUsers = (nodes: UserNode[]): number => {
    return nodes.reduce((total, node) => {
      return total + 1 + countAllUsers(node.directReports);
    }, 0);
  };

  const renderDirectReports = (reports: UserNode[], childIndentLevel: number) => {
    const subDepartmentGroups: Record<string, UserNode[]> = {};
    let hasMultipleSubDepartments = false;

    reports.forEach((reportNode) => {
      const reportDept = reportNode.user.department || "General";

      let subDept = "General";
      if (reportDept.includes(" - ")) {
        subDept = reportDept.split(" - ")[1];
        hasMultipleSubDepartments = true;
      }

      if (!subDepartmentGroups[subDept]) {
        subDepartmentGroups[subDept] = [];
      }
      subDepartmentGroups[subDept].push(reportNode);
    });

    if (hasMultipleSubDepartments && Object.keys(subDepartmentGroups).length > 1) {
      const sortedSubDepts = Object.keys(subDepartmentGroups).sort();

      return sortedSubDepts.map((subDept) => {
        const totalUsersInSubDept = countAllUsers(subDepartmentGroups[subDept]);

        return (
          <div key={subDept}>
            <div
              className="py-3 px-4 bg-indigo-50 border-l-4 border-l-indigo-500"
              style={{ paddingLeft: `${childIndentLevel * 32 + 16}px` }}
            >
              <span className="text-sm font-semibold text-indigo-800">
                {subDept} Team ({totalUsersInSubDept} members)
              </span>
            </div>

            {subDepartmentGroups[subDept].map((reportNode) => (
              <OrganizationalUserRow
                key={reportNode.user.id}
                userNode={reportNode}
                indentLevel={childIndentLevel}
              />
            ))}
          </div>
        );
      });
    } else {
      return reports.map((reportNode) => (
        <OrganizationalUserRow
          key={reportNode.user.id}
          userNode={reportNode}
          indentLevel={childIndentLevel}
        />
      ));
    }
  };

  return (
    <div className="border-b border-slate-100 last:border-b-0">
      <div
        className="flex items-center justify-between py-3 px-4 hover:bg-indigo-50 transition-colors"
        style={{ paddingLeft: `${paddingLeft + 16}px` }}
      >
        <div className="flex items-center gap-3 flex-1 min-w-0">
          {hasDirectReports ? (
            <button
              onClick={() => setExpanded(!expanded)}
              className="flex-shrink-0 p-1 hover:bg-indigo-100 rounded transition-colors"
            >
              <ChevronRight
                className={`h-4 w-4 text-slate-500 hover:text-indigo-600 transition-transform duration-200 ${
                  expanded ? "rotate-90" : ""
                }`}
              />
            </button>
          ) : (
            <div className="w-6 h-6 flex-shrink-0" />
          )}

          <Avatar className="h-8 w-8 flex-shrink-0">
            <AvatarFallback className="bg-indigo-100 text-indigo-700 text-sm font-medium">
              {user.first_name?.[0]}{user.last_name?.[0]}
            </AvatarFallback>
          </Avatar>

          <div className="min-w-0 flex-1">
            <button
              onClick={handleUserClick}
              className="text-left w-full hover:text-indigo-600 transition-colors"
            >
              <p className="font-medium text-slate-900 truncate">
                {user.first_name} {user.last_name}
              </p>
              <p className="text-sm text-slate-500 truncate">
                {user.job_title || user.email}
              </p>
            </button>
          </div>

          {hasDirectReports && (
            <Badge className="bg-indigo-100 text-indigo-700 border-transparent hover:bg-indigo-100 flex-shrink-0">
              {directReports.length} report{directReports.length !== 1 ? 's' : ''}
            </Badge>
          )}

          <Badge
            className={`flex-shrink-0 ${
              user.is_active
                ? "bg-green-100 text-green-800 border-transparent hover:bg-green-100"
                : "bg-red-100 text-red-800 border-transparent hover:bg-red-100"
            }`}
          >
            {user.is_active ? "Active" : "Inactive"}
          </Badge>
        </div>
      </div>

      {hasDirectReports && expanded && (
        <div>
          {renderDirectReports(directReports, indentLevel + 1)}
        </div>
      )}
    </div>
  );
}
