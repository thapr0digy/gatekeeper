"use client";

import { useState, useMemo } from "react";
import { WorkspaceGroup, WorkspaceGroupFilter } from "@/lib/types";
import { GroupCard } from "./GroupCard";
import { GroupFilters } from "./GroupFilters";
import { SyncStatusIndicator } from "./SyncStatusIndicator";

interface GroupListProps {
  groups: WorkspaceGroup[];
  loading?: boolean;
  onGroupSelect?: (group: WorkspaceGroup) => void;
  showSyncStatus?: boolean;
}

export function GroupList({
  groups,
  loading = false,
  onGroupSelect,
  showSyncStatus = false
}: GroupListProps) {
  const [filters, setFilters] = useState<WorkspaceGroupFilter>({});
  const [searchQuery, setSearchQuery] = useState("");
  const [viewMode, setViewMode] = useState<"grid" | "list">("grid");

  // Filter and search groups
  const filteredGroups = useMemo(() => {
    let filtered = groups;

    // Apply filters
    if (filters.email) {
      filtered = filtered.filter(group =>
        group.email.toLowerCase().includes(filters.email!.toLowerCase())
      );
    }

    if (filters.group_type) {
      filtered = filtered.filter(group => group.group_type === filters.group_type);
    }

    if (filters.is_active !== undefined) {
      filtered = filtered.filter(group => group.is_active === filters.is_active);
    }

    // Apply search query
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      filtered = filtered.filter(group =>
        group.name.toLowerCase().includes(query) ||
        group.email.toLowerCase().includes(query) ||
        group.description?.toLowerCase().includes(query)
      );
    }

    return filtered;
  }, [groups, filters, searchQuery]);

  const groupStats = useMemo(() => {
    const total = groups.length;
    const active = groups.filter(g => g.is_active).length;
    const totalMembers = groups.reduce((sum, g) => sum + g.direct_members_count, 0);

    return { total, active, totalMembers };
  }, [groups]);

  if (loading) {
    return (
      <div className="space-y-4">
        <div className="animate-pulse">
          <div className="h-8 bg-gray-200 rounded w-1/4 mb-4"></div>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {[...Array(6)].map((_, i) => (
              <div key={i} className="h-32 bg-gray-200 rounded"></div>
            ))}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header with stats */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-2xl font-bold text-gray-900">Workspace Groups</h2>
          <p className="text-sm text-gray-600 mt-1">
            {groupStats.total} groups • {groupStats.active} active • {groupStats.totalMembers} total members
          </p>
        </div>

        {showSyncStatus && (
          <div className="flex items-center gap-3">
            <SyncStatusIndicator />
            <button
              className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors"
              onClick={() => {/* TODO: Trigger sync */}}
            >
              Sync Now
            </button>
          </div>
        )}
      </div>

      {/* Search and Filters */}
      <div className="space-y-4">
        <div className="flex flex-col sm:flex-row gap-4">
          <div className="flex-1">
            <input
              type="text"
              placeholder="Search groups by name, email, or description..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
          </div>

          <div className="flex items-center gap-2">
            <button
              onClick={() => setViewMode("grid")}
              className={`p-2 rounded ${
                viewMode === "grid" ? "bg-blue-100 text-blue-600" : "text-gray-400 hover:text-gray-600"
              }`}
            >
              <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                <path d="M5 3a2 2 0 00-2 2v2a2 2 0 002 2h2a2 2 0 002-2V5a2 2 0 00-2-2H5zM5 11a2 2 0 00-2 2v2a2 2 0 002 2h2a2 2 0 002-2v-2a2 2 0 00-2-2H5zM11 5a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V5zM11 13a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z" />
              </svg>
            </button>
            <button
              onClick={() => setViewMode("list")}
              className={`p-2 rounded ${
                viewMode === "list" ? "bg-blue-100 text-blue-600" : "text-gray-400 hover:text-gray-600"
              }`}
            >
              <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                <path fillRule="evenodd" d="M3 4a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zm0 4a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zm0 4a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zm0 4a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1z" clipRule="evenodd" />
              </svg>
            </button>
          </div>
        </div>

        <GroupFilters filters={filters} onFiltersChange={setFilters} />
      </div>

      {/* Results */}
      <div className="space-y-4">
        {filteredGroups.length === 0 ? (
          <div className="text-center py-12 text-gray-500">
            <svg className="mx-auto h-12 w-12 text-gray-400 mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
            </svg>
            <p className="text-lg font-medium mb-2">No groups found</p>
            <p className="text-sm">
              {searchQuery || Object.keys(filters).length > 0
                ? "Try adjusting your search or filters"
                : "No workspace groups have been synced yet"
              }
            </p>
          </div>
        ) : (
          <>
            <div className="flex justify-between items-center">
              <p className="text-sm text-gray-600">
                Showing {filteredGroups.length} of {groups.length} groups
              </p>
            </div>

            <div className={
              viewMode === "grid"
                ? "grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4"
                : "space-y-2"
            }>
              {filteredGroups.map((group) => (
                <GroupCard
                  key={group.id}
                  group={group}
                  viewMode={viewMode}
                  onClick={onGroupSelect ? () => onGroupSelect(group) : undefined}
                />
              ))}
            </div>
          </>
        )}
      </div>
    </div>
  );
}