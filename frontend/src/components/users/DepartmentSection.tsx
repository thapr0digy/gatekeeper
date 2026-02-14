"use client";

import { useState } from "react";
import { User } from "@/lib/types";
import { ManagerRow } from "./ManagerRow";
import { UserRow } from "./UserRow";

interface DepartmentSectionProps {
  department: string;
  users: User[];
  managerIds: Set<string>;
  directReportsCache: Record<string, User[]>;
  onDirectReportsLoaded: (managerId: string, reports: User[]) => void;
}

export function DepartmentSection({
  department,
  users,
  managerIds,
  directReportsCache,
  onDirectReportsLoaded,
}: DepartmentSectionProps) {
  const [expanded, setExpanded] = useState(true);

  // Separate managers from individual contributors
  const managers = users.filter((u) => managerIds.has(u.id));
  const individualContributors = users.filter(
    (u) => !managerIds.has(u.id) && !users.some((m) => m.id === u.manager_id && m.department === department)
  );

  return (
    <div className="border border-gray-200 rounded-lg overflow-hidden mb-4">
      <button
        onClick={() => setExpanded(!expanded)}
        className="w-full flex items-center justify-between py-3 px-4 bg-gray-50 hover:bg-gray-100 transition-colors"
      >
        <div className="flex items-center gap-3">
          <svg
            className={`w-5 h-5 text-gray-400 transition-transform ${expanded ? "rotate-90" : ""}`}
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
          <span className="font-semibold text-gray-900">{department}</span>
          <span className="text-sm text-gray-500">({users.length} users)</span>
        </div>
      </button>

      {expanded && (
        <div className="bg-white">
          {managers.map((manager) => (
            <ManagerRow
              key={manager.id}
              manager={manager}
              indentLevel={0}
              directReportsCache={directReportsCache}
              onDirectReportsLoaded={onDirectReportsLoaded}
            />
          ))}
          {individualContributors.map((user) => (
            <UserRow
              key={user.id}
              user={user}
              indentLevel={1}
            />
          ))}
          {users.length === 0 && (
            <div className="py-4 px-4 text-gray-500 text-sm text-center">
              No users in this department
            </div>
          )}
        </div>
      )}
    </div>
  );
}
