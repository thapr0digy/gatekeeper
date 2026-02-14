"use client";

import { useRouter } from "next/navigation";
import { User } from "@/lib/types";

interface UserRowProps {
  user: User;
  indentLevel?: number;
}

export function UserRow({ user, indentLevel = 0 }: UserRowProps) {
  const router = useRouter();

  const paddingClass = indentLevel === 0 ? "pl-4" : indentLevel === 1 ? "pl-8" : "pl-12";

  return (
    <div
      onClick={() => router.push(`/users/${user.id}`)}
      className={`flex items-center justify-between py-3 px-4 ${paddingClass} cursor-pointer hover:bg-gray-50 border-b border-gray-100`}
    >
      <div className="flex items-center gap-3">
        <div className="w-8 h-8 rounded-full bg-gray-200 flex items-center justify-center text-sm font-medium text-gray-600">
          {user.first_name?.[0]}{user.last_name?.[0]}
        </div>
        <div>
          <p className="font-medium text-gray-900">
            {user.first_name ? `${user.first_name} ${user.last_name}` : user.email}
          </p>
          <p className="text-sm text-gray-500">{user.job_title || user.email}</p>
        </div>
      </div>
      <div className="text-sm text-gray-500">
        {user.department || ""}
      </div>
    </div>
  );
}
