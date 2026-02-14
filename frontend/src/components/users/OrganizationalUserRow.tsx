"use client";

import { useState } from "react";
import { User } from "@/lib/types";
import { useRouter } from "next/navigation";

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
  const paddingLeft = indentLevel * 32; // 32px per level

  const handleUserClick = () => {
    router.push(`/users/${user.id}`);
  };

  // Function to count all users in a subtree recursively
  const countAllUsers = (nodes: UserNode[]): number => {
    return nodes.reduce((total, node) => {
      return total + 1 + countAllUsers(node.directReports);
    }, 0);
  };

  // Function to render direct reports with potential subheadings for different teams
  const renderDirectReports = (reports: UserNode[], childIndentLevel: number) => {
    // Check if we need subheadings by looking at sub-departments
    const subDepartmentGroups: Record<string, UserNode[]> = {};
    let hasMultipleSubDepartments = false;

    reports.forEach((reportNode) => {
      const reportDept = reportNode.user.department || "General";

      // Extract sub-department (e.g., "Engineering - Backend" -> "Backend")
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

    // If we have multiple sub-departments, render with subheadings
    if (hasMultipleSubDepartments && Object.keys(subDepartmentGroups).length > 1) {
      const sortedSubDepts = Object.keys(subDepartmentGroups).sort();

      return sortedSubDepts.map((subDept) => {
        const totalUsersInSubDept = countAllUsers(subDepartmentGroups[subDept]);

        return (
          <div key={subDept}>
            {/* Sub-department heading */}
            <div
              className="py-3 px-4 bg-blue-50 border-l-4 border-l-blue-500"
              style={{ paddingLeft: `${childIndentLevel * 32 + 16}px` }}
            >
              <span className="text-sm font-semibold text-blue-800">
                {subDept} Team ({totalUsersInSubDept} members)
              </span>
            </div>

            {/* Users in this sub-department */}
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
      // No subheadings needed, render directly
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
    <div className="border-b border-gray-100 last:border-b-0">
      {/* User Row */}
      <div
        className="flex items-center justify-between py-3 px-4 hover:bg-blue-50 transition-all duration-200"
        style={{ paddingLeft: `${paddingLeft + 16}px` }}
      >
        <div className="flex items-center gap-3 flex-1 min-w-0">
          {/* Expand/Collapse for managers with direct reports */}
          {hasDirectReports ? (
            <button
              onClick={() => setExpanded(!expanded)}
              className="flex-shrink-0 p-1 hover:bg-blue-100 rounded transition-all duration-200"
            >
              <svg
                className={`w-4 h-4 text-gray-500 hover:text-blue-600 transition-all duration-200 ${
                  expanded ? "rotate-90" : ""
                }`}
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M9 5l7 7-7 7"
                />
              </svg>
            </button>
          ) : (
            <div className="w-6 h-6 flex-shrink-0" /> // Spacer for alignment
          )}

          {/* User Avatar */}
          <div className="w-8 h-8 rounded-full bg-blue-100 flex items-center justify-center text-sm font-medium text-blue-700 flex-shrink-0">
            {user.first_name?.[0]}{user.last_name?.[0]}
          </div>

          {/* User Info */}
          <div className="min-w-0 flex-1">
            <button
              onClick={handleUserClick}
              className="text-left w-full hover:text-blue-600 transition-colors duration-200"
            >
              <p className="font-medium text-gray-900 truncate">
                {user.first_name} {user.last_name}
              </p>
              <p className="text-sm text-gray-600 truncate">
                {user.job_title || user.email}
              </p>
            </button>
          </div>

          {/* Direct Reports Count */}
          {hasDirectReports && (
            <span className="text-xs text-blue-700 bg-blue-100 px-2 py-1 rounded-full flex-shrink-0 font-medium">
              {directReports.length} report{directReports.length !== 1 ? 's' : ''}
            </span>
          )}

          {/* Status Badge */}
          <span
            className={`text-xs px-2 py-1 rounded-full font-medium flex-shrink-0 ${
              user.is_active
                ? "bg-emerald-100 text-emerald-700"
                : "bg-rose-100 text-rose-700"
            }`}
          >
            {user.is_active ? "Active" : "Inactive"}
          </span>
        </div>
      </div>

      {/* Direct Reports */}
      {hasDirectReports && expanded && (
        <div>
          {renderDirectReports(directReports, indentLevel + 1)}
        </div>
      )}
    </div>
  );
}