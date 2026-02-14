"use client";

import { useState } from "react";
import { User } from "@/lib/types";
import { DepartmentSection } from "./DepartmentSection";

interface ChildDepartment {
  childDepartment: string;
  users: User[];
}

interface ParentDepartmentSectionProps {
  parentDepartment: string;
  childDepartments: ChildDepartment[];
  managerIds: Set<string>;
  directReportsCache: Record<string, User[]>;
  onDirectReportsLoaded: (managerId: string, reports: User[]) => void;
}

export function ParentDepartmentSection({
  parentDepartment,
  childDepartments,
  managerIds,
  directReportsCache,
  onDirectReportsLoaded,
}: ParentDepartmentSectionProps) {
  const [expanded, setExpanded] = useState(true);

  const totalUsers = childDepartments.reduce((sum, child) => sum + child.users.length, 0);

  return (
    <div className="border border-gray-300 rounded-lg overflow-hidden">
      {/* Parent Department Header */}
      <button
        onClick={() => setExpanded(!expanded)}
        className="w-full flex items-center justify-between py-4 px-6 bg-gray-100 hover:bg-gray-200 transition-colors border-b border-gray-200"
      >
        <div className="flex items-center gap-3">
          <svg
            className={`w-5 h-5 text-gray-600 transition-transform ${expanded ? "rotate-90" : ""}`}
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
          <span className="text-lg font-bold text-gray-900">{parentDepartment}</span>
          <span className="text-sm text-gray-600">({totalUsers} users)</span>
        </div>
      </button>

      {expanded && (
        <div className="bg-white">
          {childDepartments.map(({ childDepartment, users }) => (
            <div key={childDepartment} className="border-l-4 border-l-blue-200 ml-4">
              <DepartmentSection
                department={childDepartment}
                users={users}
                managerIds={managerIds}
                directReportsCache={directReportsCache}
                onDirectReportsLoaded={onDirectReportsLoaded}
              />
            </div>
          ))}
        </div>
      )}
    </div>
  );
}