"use client";

import { useState } from "react";
import { User } from "@/lib/types";
import { OrganizationalUserRow } from "./OrganizationalUserRow";

interface UserNode {
  user: User;
  directReports: UserNode[];
}

interface OrganizationalDepartmentSectionProps {
  parentDepartment: string;
  topLevelUsers: UserNode[];
}

export function OrganizationalDepartmentSection({
  parentDepartment,
  topLevelUsers,
}: OrganizationalDepartmentSectionProps) {
  const [expanded, setExpanded] = useState(true);

  // Count total users in this department hierarchy
  function countUsers(nodes: UserNode[]): number {
    return nodes.reduce((total, node) => {
      return total + 1 + countUsers(node.directReports);
    }, 0);
  }

  const totalUsers = countUsers(topLevelUsers);

  return (
    <div className="border border-gray-200 rounded-xl overflow-hidden shadow-md bg-white">
      {/* Parent Department Header */}
      <button
        onClick={() => setExpanded(!expanded)}
        className="w-full flex items-center justify-between py-4 px-6 bg-blue-600 hover:bg-blue-700 transition-all duration-200 text-white"
      >
        <div className="flex items-center gap-3">
          <svg
            className={`w-5 h-5 text-white transition-transform duration-200 ${expanded ? "rotate-90" : ""}`}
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
          <span className="text-lg font-bold text-white">{parentDepartment}</span>
          <span className="text-sm text-blue-100 bg-blue-500 px-3 py-1 rounded-full">({totalUsers} users)</span>
        </div>
      </button>

      {expanded && (
        <div className="bg-white">
          {topLevelUsers.map((userNode) => (
            <OrganizationalUserRow
              key={userNode.user.id}
              userNode={userNode}
              indentLevel={0}
            />
          ))}
          {topLevelUsers.length === 0 && (
            <div className="py-4 px-6 text-gray-500 text-sm text-center">
              No users in this department
            </div>
          )}
        </div>
      )}
    </div>
  );
}