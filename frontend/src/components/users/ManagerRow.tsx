"use client";

import { useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { User } from "@/lib/types";
import { getDirectReports } from "@/lib/api";
import { UserRow } from "./UserRow";

interface ManagerRowProps {
  manager: User;
  indentLevel?: number;
  directReportsCache: Record<string, User[]>;
  onDirectReportsLoaded: (managerId: string, reports: User[]) => void;
}

export function ManagerRow({
  manager,
  indentLevel = 0,
  directReportsCache,
  onDirectReportsLoaded,
}: ManagerRowProps) {
  const router = useRouter();
  const [expanded, setExpanded] = useState(false);
  const [loading, setLoading] = useState(false);

  const directReports = directReportsCache[manager.id] || [];
  const hasLoadedReports = manager.id in directReportsCache;

  const paddingClass = indentLevel === 0 ? "pl-4" : indentLevel === 1 ? "pl-8" : "pl-12";

  useEffect(() => {
    if (expanded && !hasLoadedReports && !loading) {
      setLoading(true);
      getDirectReports(manager.id).then((response) => {
        if (response.data) {
          onDirectReportsLoaded(manager.id, response.data);
        } else {
          onDirectReportsLoaded(manager.id, []);
        }
        setLoading(false);
      });
    }
  }, [expanded, hasLoadedReports, loading, manager.id, onDirectReportsLoaded]);

  const handleToggle = (e: React.MouseEvent) => {
    e.stopPropagation();
    setExpanded(!expanded);
  };

  const handleRowClick = () => {
    router.push(`/users/${manager.id}`);
  };

  return (
    <div>
      <div
        className={`flex items-center justify-between py-3 px-4 ${paddingClass} cursor-pointer hover:bg-gray-50 border-b border-gray-100`}
      >
        <div className="flex items-center gap-3">
          <button
            onClick={handleToggle}
            className="w-6 h-6 flex items-center justify-center text-gray-400 hover:text-gray-600"
          >
            <svg
              className={`w-4 h-4 transition-transform ${expanded ? "rotate-90" : ""}`}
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
          <div
            onClick={handleRowClick}
            className="flex items-center gap-3 flex-1"
          >
            <div className="w-8 h-8 rounded-full bg-blue-100 flex items-center justify-center text-sm font-medium text-blue-600">
              {manager.first_name?.[0]}{manager.last_name?.[0]}
            </div>
            <div>
              <p className="font-medium text-gray-900">
                {manager.first_name ? `${manager.first_name} ${manager.last_name}` : manager.email}
              </p>
              <p className="text-sm text-gray-500">{manager.job_title || "Manager"}</p>
            </div>
          </div>
        </div>
        <span className="text-xs text-gray-500">
          {hasLoadedReports ? `${directReports.length} reports` : ""}
        </span>
      </div>

      {expanded && (
        <div>
          {loading ? (
            <div className={`py-3 ${paddingClass} pl-16`}>
              <div className="flex items-center gap-2 text-gray-500 text-sm">
                <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-gray-400"></div>
                Loading direct reports...
              </div>
            </div>
          ) : directReports.length === 0 ? (
            <div className={`py-3 ${paddingClass} pl-16 text-gray-500 text-sm`}>
              No direct reports
            </div>
          ) : (
            directReports.map((report) => (
              <UserRow
                key={report.id}
                user={report}
                indentLevel={indentLevel + 2}
              />
            ))
          )}
        </div>
      )}
    </div>
  );
}
