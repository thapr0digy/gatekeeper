"use client";

import { useState, useMemo, useCallback } from "react";
import { User } from "@/lib/types";
import { OrganizationalDepartmentSection } from "./OrganizationalDepartmentSection";

interface UserNode {
  user: User;
  directReports: UserNode[];
}

interface UserHierarchyViewProps {
  users: User[];
  searchQuery: string;
}

export function UserHierarchyView({ users, searchQuery }: UserHierarchyViewProps) {
  const [directReportsCache, setDirectReportsCache] = useState<Record<string, User[]>>({});

  const filteredUsers = useMemo(() => {
    if (!searchQuery) return users;
    const query = searchQuery.toLowerCase();
    return users.filter(
      (u) =>
        `${u.first_name} ${u.last_name}`.toLowerCase().includes(query) ||
        u.email.toLowerCase().includes(query) ||
        u.department?.toLowerCase().includes(query) ||
        u.job_title?.toLowerCase().includes(query)
    );
  }, [users, searchQuery]);

  const managerIds = useMemo(() => {
    const ids = new Set<string>();
    users.forEach((u) => {
      if (u.manager_id) {
        ids.add(u.manager_id);
      }
    });
    return ids;
  }, [users]);

  const organizationalHierarchy = useMemo(() => {
    const userMap = new Map<string, User>();
    const usedUserIds = new Set<string>();

    filteredUsers.forEach((user) => {
      userMap.set(user.id, user);
    });

    const departmentHeads = filteredUsers.filter((user) => {
      if (user.job_title?.includes('CEO') ||
          user.job_title?.includes('Chief') ||
          user.department === 'Executive') {
        return false;
      }

      return user.job_title?.includes('VP') ||
             !user.manager_id ||
             !userMap.has(user.manager_id) ||
             userMap.get(user.manager_id)?.job_title?.includes('CEO') ||
             userMap.get(user.manager_id)?.job_title?.includes('Chief') ||
             userMap.get(user.manager_id)?.department === 'Executive';
    });

    function buildUserHierarchy(user: User): UserNode {
      usedUserIds.add(user.id);

      const directReports = filteredUsers
        .filter((u) => u.manager_id === user.id && !usedUserIds.has(u.id))
        .map((report) => buildUserHierarchy(report));

      return {
        user,
        directReports,
      };
    }

    const departmentHierarchy = departmentHeads.map(buildUserHierarchy);

    const remainingUsers = filteredUsers.filter(user =>
      !usedUserIds.has(user.id) &&
      !user.job_title?.includes('CEO') &&
      !user.job_title?.includes('Chief') &&
      user.department !== 'Executive'
    );

    const remainingNodes = remainingUsers.map(user => ({
      user,
      directReports: [] as UserNode[]
    }));

    const allHierarchies = [...departmentHierarchy, ...remainingNodes];

    const departmentGroups: Record<string, UserNode[]> = {};

    allHierarchies.forEach((node) => {
      const fullDept = node.user.department || "Unassigned";
      const parentDept = fullDept.includes(" - ") ? fullDept.split(" - ")[0] : fullDept;

      if (!departmentGroups[parentDept]) {
        departmentGroups[parentDept] = [];
      }
      departmentGroups[parentDept].push(node);
    });

    const sortedParentDepts = Object.keys(departmentGroups).sort((a, b) => {
      if (a === "Unassigned") return 1;
      if (b === "Unassigned") return -1;
      return a.localeCompare(b);
    });

    return sortedParentDepts.map((parentDept) => ({
      parentDepartment: parentDept,
      topLevelUsers: departmentGroups[parentDept],
    }));
  }, [filteredUsers]);

  const handleDirectReportsLoaded = useCallback((managerId: string, reports: User[]) => {
    setDirectReportsCache((prev) => ({
      ...prev,
      [managerId]: reports,
    }));
  }, []);

  if (filteredUsers.length === 0) {
    return (
      <div className="text-center py-8 text-slate-500">
        {searchQuery ? "No users match your search" : "No users found"}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {organizationalHierarchy.map(({ parentDepartment, topLevelUsers }) => (
        <OrganizationalDepartmentSection
          key={parentDepartment}
          parentDepartment={parentDepartment}
          topLevelUsers={topLevelUsers}
        />
      ))}
    </div>
  );
}
