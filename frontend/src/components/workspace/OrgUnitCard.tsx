"use client";

import { WorkspaceOrgUnit, User } from "@/lib/types";
import { formatDistanceToNow } from "date-fns";

interface OrgUnitCardProps {
  orgUnit: WorkspaceOrgUnit;
  onClose?: () => void;
  onUserSelect?: (user: User) => void;
}

export function OrgUnitCard({ orgUnit, onClose, onUserSelect }: OrgUnitCardProps) {
  const formatLastSynced = (dateString?: string) => {
    if (!dateString) return "Never synced";
    try {
      return formatDistanceToNow(new Date(dateString), { addSuffix: true });
    } catch {
      return "Unknown";
    }
  };

  const getPathSegments = (path: string) => {
    return path.split('/').filter(segment => segment.length > 0);
  };

  const userCount = orgUnit.users?.length || 0;
  const childCount = orgUnit.child_org_units?.length || 0;

  return (
    <div className="bg-white border border-gray-200 rounded-lg shadow-sm">
      {/* Header */}
      <div className="border-b border-gray-200 p-4">
        <div className="flex items-start justify-between">
          <div className="flex items-center space-x-3 flex-1 min-w-0">
            <div className="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center">
              <svg
                className="w-6 h-6 text-blue-600"
                fill="currentColor"
                viewBox="0 0 20 20"
              >
                <path
                  fillRule="evenodd"
                  d="M4 4a2 2 0 012-2h8a2 2 0 012 2v12a2 2 0 01-2 2H6a2 2 0 01-2-2V4zm2 0v12h8V4H6z"
                  clipRule="evenodd"
                />
                <path d="M8 6h4v2H8V6zM8 10h4v2H8v-2z" />
              </svg>
            </div>

            <div className="flex-1 min-w-0">
              <h3 className="text-lg font-semibold text-gray-900 truncate">
                {orgUnit.name}
              </h3>
              <div className="flex items-center space-x-2 mt-1">
                <span className={`inline-flex items-center px-2 py-1 rounded-full text-xs font-medium ${
                  orgUnit.is_active
                    ? "bg-green-100 text-green-800"
                    : "bg-gray-100 text-gray-800"
                }`}>
                  {orgUnit.is_active ? "Active" : "Inactive"}
                </span>
              </div>
            </div>
          </div>

          {onClose && (
            <button
              onClick={onClose}
              className="ml-4 text-gray-400 hover:text-gray-600 transition-colors"
            >
              <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                <path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd" />
              </svg>
            </button>
          )}
        </div>
      </div>

      {/* Content */}
      <div className="p-4 space-y-4">
        {/* Path Breadcrumbs */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            Organization Path
          </label>
          <div className="flex items-center space-x-1 text-sm">
            {getPathSegments(orgUnit.org_unit_path).map((segment, index, array) => (
              <div key={index} className="flex items-center">
                <span className="text-gray-600">{segment}</span>
                {index < array.length - 1 && (
                  <svg className="w-3 h-3 text-gray-400 mx-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clipRule="evenodd" />
                  </svg>
                )}
              </div>
            ))}
          </div>
        </div>

        {/* Statistics */}
        <div className="grid grid-cols-2 gap-4">
          <div className="bg-gray-50 rounded-lg p-3">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-600">Users</p>
                <p className="text-lg font-semibold text-gray-900">{userCount}</p>
              </div>
              <div className="w-8 h-8 bg-blue-100 rounded-lg flex items-center justify-center">
                <svg className="w-4 h-4 text-blue-600" fill="currentColor" viewBox="0 0 20 20">
                  <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </div>
            </div>
          </div>

          <div className="bg-gray-50 rounded-lg p-3">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-600">Child Units</p>
                <p className="text-lg font-semibold text-gray-900">{childCount}</p>
              </div>
              <div className="w-8 h-8 bg-green-100 rounded-lg flex items-center justify-center">
                <svg className="w-4 h-4 text-green-600" fill="currentColor" viewBox="0 0 20 20">
                  <path fillRule="evenodd" d="M5 3a2 2 0 00-2 2v2a2 2 0 002 2h2a2 2 0 002-2V5a2 2 0 00-2-2H5zM5 11a2 2 0 00-2 2v2a2 2 0 002 2h2a2 2 0 002-2v-2a2 2 0 00-2-2H5zM11 5a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V5zM11 13a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z" clipRule="evenodd" />
                </svg>
              </div>
            </div>
          </div>
        </div>

        {/* Metadata */}
        <div className="space-y-3">
          <div>
            <label className="block text-sm font-medium text-gray-700">
              Google Org Unit ID
            </label>
            <p className="mt-1 text-sm text-gray-900 font-mono bg-gray-50 px-2 py-1 rounded">
              {orgUnit.google_org_unit_id}
            </p>
          </div>

          <div className="flex items-center justify-between text-sm">
            <span className="text-gray-600">Last synced</span>
            <span className="text-gray-900 font-medium">
              {formatLastSynced(orgUnit.last_synced_at)}
            </span>
          </div>

          <div className="flex items-center justify-between text-sm">
            <span className="text-gray-600">Created</span>
            <span className="text-gray-900">
              {formatDistanceToNow(new Date(orgUnit.created_at), { addSuffix: true })}
            </span>
          </div>
        </div>

        {/* Users List */}
        {orgUnit.users && orgUnit.users.length > 0 && (
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-3">
              Users ({orgUnit.users.length})
            </label>
            <div className="space-y-2 max-h-48 overflow-y-auto">
              {orgUnit.users.map((user) => (
                <div
                  key={user.id}
                  className={`flex items-center justify-between p-2 border border-gray-200 rounded ${
                    onUserSelect ? "cursor-pointer hover:bg-gray-50" : ""
                  }`}
                  onClick={() => onUserSelect && onUserSelect(user)}
                >
                  <div className="flex items-center space-x-3 flex-1 min-w-0">
                    <div className="w-8 h-8 bg-gray-200 rounded-full flex items-center justify-center">
                      <span className="text-sm font-medium text-gray-600">
                        {user.first_name[0]}{user.last_name[0]}
                      </span>
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-gray-900 truncate">
                        {user.first_name} {user.last_name}
                      </p>
                      <p className="text-xs text-gray-600 truncate">
                        {user.email}
                      </p>
                      {user.job_title && (
                        <p className="text-xs text-gray-500 truncate">
                          {user.job_title}
                        </p>
                      )}
                    </div>
                  </div>
                  <div className={`w-2 h-2 rounded-full ${
                    user.is_active ? "bg-green-500" : "bg-gray-400"
                  }`} />
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Child Org Units */}
        {orgUnit.child_org_units && orgUnit.child_org_units.length > 0 && (
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-3">
              Child Units ({orgUnit.child_org_units.length})
            </label>
            <div className="space-y-2 max-h-32 overflow-y-auto">
              {orgUnit.child_org_units.map((childUnit) => (
                <div
                  key={childUnit.id}
                  className="flex items-center justify-between p-2 border border-gray-200 rounded"
                >
                  <div className="flex items-center space-x-2 flex-1 min-w-0">
                    <svg className="w-4 h-4 text-gray-400" fill="currentColor" viewBox="0 0 20 20">
                      <path fillRule="evenodd" d="M4 4a2 2 0 012-2h8a2 2 0 012 2v12a2 2 0 01-2 2H6a2 2 0 01-2-2V4zm2 0v12h8V4H6z" clipRule="evenodd" />
                    </svg>
                    <p className="text-sm font-medium text-gray-900 truncate">
                      {childUnit.name}
                    </p>
                  </div>
                  <div className={`w-2 h-2 rounded-full ${
                    childUnit.is_active ? "bg-green-500" : "bg-gray-400"
                  }`} />
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}