"use client";

import { useState } from "react";
import { ChevronRight } from "lucide-react";
import { User } from "@/lib/types";
import { Badge } from "@/components/ui/badge";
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

  function countUsers(nodes: UserNode[]): number {
    return nodes.reduce((total, node) => {
      return total + 1 + countUsers(node.directReports);
    }, 0);
  }

  const totalUsers = countUsers(topLevelUsers);

  return (
    <div className="border border-slate-200 rounded-xl overflow-hidden shadow-sm bg-white">
      <button
        onClick={() => setExpanded(!expanded)}
        className="w-full flex items-center justify-between py-4 px-6 bg-indigo-600 hover:bg-indigo-700 transition-colors text-white"
      >
        <div className="flex items-center gap-3">
          <ChevronRight
            className={`h-5 w-5 text-white transition-transform duration-200 ${expanded ? "rotate-90" : ""}`}
          />
          <span className="text-lg font-bold text-white">{parentDepartment}</span>
          <Badge className="bg-indigo-500 text-indigo-100 border-transparent hover:bg-indigo-500">
            {totalUsers} users
          </Badge>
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
            <div className="py-4 px-6 text-slate-500 text-sm text-center">
              No users in this department
            </div>
          )}
        </div>
      )}
    </div>
  );
}
