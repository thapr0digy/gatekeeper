"use client";

import { WorkspaceGroup } from "@/lib/types";
import { formatDistanceToNow } from "date-fns";

interface GroupCardProps {
  group: WorkspaceGroup;
  viewMode: "grid" | "list";
  onClick?: () => void;
}

export function GroupCard({ group, viewMode, onClick }: GroupCardProps) {
  const handleClick = () => {
    if (onClick) {
      onClick();
    }
  };

  const formatLastSynced = (dateString?: string) => {
    if (!dateString) return "Never synced";
    try {
      return formatDistanceToNow(new Date(dateString), { addSuffix: true });
    } catch {
      return "Unknown";
    }
  };

  const getMemberTypeIcon = (type: string) => {
    switch (type) {
      case "user":
        return "👥";
      case "security":
        return "🔒";
      case "distribution":
        return "📧";
      default:
        return "📋";
    }
  };

  const getStatusColor = (isActive: boolean) => {
    return isActive ? "text-green-600" : "text-gray-400";
  };

  if (viewMode === "list") {
    return (
      <div
        className={`bg-white border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow ${
          onClick ? "cursor-pointer hover:border-blue-300" : ""
        }`}
        onClick={handleClick}
      >
        <div className="flex items-center justify-between">
          <div className="flex items-center space-x-4 flex-1 min-w-0">
            <div className="flex-shrink-0">
              <span className="text-2xl">{getMemberTypeIcon(group.group_type)}</span>
            </div>

            <div className="flex-1 min-w-0">
              <div className="flex items-center space-x-2">
                <h3 className="font-medium text-gray-900 truncate">{group.name}</h3>
                <span className={`inline-flex items-center px-2 py-1 rounded-full text-xs font-medium ${
                  group.is_active ? "bg-green-100 text-green-800" : "bg-gray-100 text-gray-800"
                }`}>
                  {group.is_active ? "Active" : "Inactive"}
                </span>
              </div>
              <p className="text-sm text-gray-600 truncate">{group.email}</p>
              {group.description && (
                <p className="text-xs text-gray-500 truncate mt-1">{group.description}</p>
              )}
            </div>
          </div>

          <div className="flex items-center space-x-6 text-sm text-gray-500">
            <div className="text-center">
              <div className="font-medium text-gray-900">{group.direct_members_count}</div>
              <div className="text-xs">Members</div>
            </div>
            <div className="text-center min-w-0">
              <div className="font-medium text-gray-900 capitalize">{group.group_type}</div>
              <div className="text-xs">Type</div>
            </div>
            <div className="text-center min-w-0">
              <div className="font-medium text-gray-900 text-xs">{formatLastSynced(group.last_synced_at)}</div>
              <div className="text-xs">Last Synced</div>
            </div>
          </div>
        </div>
      </div>
    );
  }

  // Grid view
  return (
    <div
      className={`bg-white border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow ${
        onClick ? "cursor-pointer hover:border-blue-300" : ""
      }`}
      onClick={handleClick}
    >
      <div className="space-y-3">
        {/* Header */}
        <div className="flex items-start justify-between">
          <div className="flex items-center space-x-2 flex-1 min-w-0">
            <span className="text-xl flex-shrink-0">{getMemberTypeIcon(group.group_type)}</span>
            <h3 className="font-medium text-gray-900 truncate">{group.name}</h3>
          </div>
          <span className={`inline-flex items-center px-2 py-1 rounded-full text-xs font-medium flex-shrink-0 ${
            group.is_active ? "bg-green-100 text-green-800" : "bg-gray-100 text-gray-800"
          }`}>
            {group.is_active ? "Active" : "Inactive"}
          </span>
        </div>

        {/* Email */}
        <div>
          <p className="text-sm text-gray-600 truncate" title={group.email}>
            {group.email}
          </p>
        </div>

        {/* Description */}
        {group.description && (
          <div>
            <p className="text-xs text-gray-500 line-clamp-2" title={group.description}>
              {group.description}
            </p>
          </div>
        )}

        {/* Stats */}
        <div className="flex items-center justify-between pt-2 border-t border-gray-100">
          <div className="flex items-center space-x-4 text-sm">
            <div className="flex items-center space-x-1">
              <svg className="w-4 h-4 text-gray-400" fill="currentColor" viewBox="0 0 20 20">
                <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span className="text-gray-600">{group.direct_members_count} members</span>
            </div>
          </div>

          <div className="text-xs text-gray-500">
            <span className="capitalize">{group.group_type}</span>
          </div>
        </div>

        {/* Last synced */}
        <div className="text-xs text-gray-500 pt-1">
          <span>Last synced: {formatLastSynced(group.last_synced_at)}</span>
        </div>
      </div>
    </div>
  );
}