"use client";

import { useState, useMemo } from "react";
import { WorkspaceOrgUnit, WorkspaceOrgUnitFilter, User } from "@/lib/types";
import { OrgUnitTree } from "./OrgUnitTree";
import { OrgUnitCard } from "./OrgUnitCard";
import { OrgUnitFilters } from "./OrgUnitFilters";
import { SyncStatusIndicator } from "./SyncStatusIndicator";

interface OrgUnitListProps {
  orgUnits: WorkspaceOrgUnit[];
  loading?: boolean;
  onUnitSelect?: (unit: WorkspaceOrgUnit) => void;
  onUserSelect?: (user: User) => void;
  showSyncStatus?: boolean;
}

export function OrgUnitList({
  orgUnits,
  loading = false,
  onUnitSelect,
  onUserSelect,
  showSyncStatus = false
}: OrgUnitListProps) {
  const [filters, setFilters] = useState<WorkspaceOrgUnitFilter>({});
  const [selectedUnit, setSelectedUnit] = useState<WorkspaceOrgUnit | null>(null);
  const [viewMode, setViewMode] = useState<"tree" | "card">("tree");

  // Filter org units based on current filters
  const filteredOrgUnits = useMemo(() => {
    let filtered = orgUnits;

    // Apply filters
    if (filters.parent_id) {
      filtered = filtered.filter(unit => unit.parent_org_unit_id === filters.parent_id);
    }

    if (filters.is_active !== undefined) {
      filtered = filtered.filter(unit => unit.is_active === filters.is_active);
    }

    if (filters.path_prefix) {
      const prefix = filters.path_prefix.toLowerCase();
      filtered = filtered.filter(unit =>
        unit.org_unit_path.toLowerCase().startsWith(prefix)
      );
    }

    return filtered;
  }, [orgUnits, filters]);

  const orgUnitStats = useMemo(() => {
    const total = orgUnits.length;
    const active = orgUnits.filter(unit => unit.is_active).length;
    const totalUsers = orgUnits.reduce((sum, unit) => sum + (unit.users?.length || 0), 0);
    const rootUnits = orgUnits.filter(unit => !unit.parent_org_unit_id).length;

    return { total, active, totalUsers, rootUnits };
  }, [orgUnits]);

  const handleUnitSelect = (unit: WorkspaceOrgUnit) => {
    setSelectedUnit(unit);
    if (onUnitSelect) {
      onUnitSelect(unit);
    }
  };

  const handleUserSelect = (user: User) => {
    if (onUserSelect) {
      onUserSelect(user);
    }
  };

  if (loading) {
    return (
      <div className="space-y-4">
        <div className="animate-pulse">
          <div className="h-8 bg-gray-200 rounded w-1/4 mb-4"></div>
          <div className="space-y-2">
            {[...Array(8)].map((_, i) => (
              <div key={i} className="h-12 bg-gray-200 rounded" style={{ marginLeft: `${(i % 3) * 24}px` }}></div>
            ))}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header with stats */}
      <div className="flex flex-col lg:flex-row justify-between items-start lg:items-center gap-4">
        <div>
          <h2 className="text-2xl font-bold text-gray-900">Organizational Structure</h2>
          <p className="text-sm text-gray-600 mt-1">
            {orgUnitStats.total} units • {orgUnitStats.rootUnits} root units • {orgUnitStats.active} active • {orgUnitStats.totalUsers} total users
          </p>
        </div>

        <div className="flex items-center gap-4">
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

          <div className="flex items-center gap-2 border border-gray-300 rounded-lg p-1">
            <button
              onClick={() => setViewMode("tree")}
              className={`px-3 py-1 text-sm rounded transition-colors ${
                viewMode === "tree"
                  ? "bg-blue-100 text-blue-600 font-medium"
                  : "text-gray-600 hover:text-gray-900"
              }`}
            >
              Tree View
            </button>
            <button
              onClick={() => setViewMode("card")}
              className={`px-3 py-1 text-sm rounded transition-colors ${
                viewMode === "card"
                  ? "bg-blue-100 text-blue-600 font-medium"
                  : "text-gray-600 hover:text-gray-900"
              }`}
            >
              Card View
            </button>
          </div>
        </div>
      </div>

      {/* Filters */}
      <OrgUnitFilters
        filters={filters}
        onFiltersChange={setFilters}
        orgUnits={orgUnits}
      />

      {/* Content */}
      {filteredOrgUnits.length === 0 ? (
        <div className="text-center py-12 text-gray-500">
          <svg className="mx-auto h-12 w-12 text-gray-400 mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 11H5m14-7l-7 7 7 7M5 4l7 7-7 7" />
          </svg>
          <p className="text-lg font-medium mb-2">No organizational units found</p>
          <p className="text-sm">
            {Object.keys(filters).length > 0
              ? "Try adjusting your filters"
              : "No organizational units have been synced yet"
            }
          </p>
        </div>
      ) : (
        <div className="space-y-4">
          <div className="flex justify-between items-center">
            <p className="text-sm text-gray-600">
              Showing {filteredOrgUnits.length} of {orgUnits.length} organizational units
            </p>
          </div>

          {viewMode === "tree" ? (
            <div className={selectedUnit ? "grid grid-cols-1 lg:grid-cols-2 gap-6" : ""}>
              <div className={selectedUnit ? "" : "max-w-none"}>
                <OrgUnitTree
                  orgUnits={filteredOrgUnits}
                  onUnitSelect={handleUnitSelect}
                  selectedUnitId={selectedUnit?.id}
                  showUserCount={true}
                />
              </div>

              {selectedUnit && (
                <div className="lg:sticky lg:top-6 lg:self-start">
                  <OrgUnitCard
                    orgUnit={selectedUnit}
                    onClose={() => setSelectedUnit(null)}
                    onUserSelect={handleUserSelect}
                  />
                </div>
              )}
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
              {filteredOrgUnits.map((unit) => (
                <div key={unit.id} className="cursor-pointer" onClick={() => handleUnitSelect(unit)}>
                  <OrgUnitCard
                    orgUnit={unit}
                    onUserSelect={handleUserSelect}
                  />
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
}