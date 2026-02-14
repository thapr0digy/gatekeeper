"use client";

import { WorkspaceOrgUnitFilter, WorkspaceOrgUnit } from "@/lib/types";

interface OrgUnitFiltersProps {
  filters: WorkspaceOrgUnitFilter;
  onFiltersChange: (filters: WorkspaceOrgUnitFilter) => void;
  orgUnits?: WorkspaceOrgUnit[]; // For parent unit dropdown
}

const STATUS_OPTIONS = [
  { value: "", label: "All Status" },
  { value: "true", label: "Active" },
  { value: "false", label: "Inactive" },
];

export function OrgUnitFilters({ filters, onFiltersChange, orgUnits = [] }: OrgUnitFiltersProps) {
  const updateFilter = (key: keyof WorkspaceOrgUnitFilter, value: string) => {
    const newFilters = { ...filters };

    if (!value) {
      delete newFilters[key];
    } else if (key === "is_active") {
      newFilters[key] = value === "true";
    } else {
      newFilters[key] = value;
    }

    onFiltersChange(newFilters);
  };

  const hasActiveFilters = Object.keys(filters).length > 0;

  const clearFilters = () => {
    onFiltersChange({});
  };

  // Get parent org units (units with children) for the dropdown
  const parentOrgUnits = orgUnits.filter(unit => {
    // A unit is a parent if other units reference it as parent
    return orgUnits.some(otherUnit => otherUnit.parent_org_unit_id === unit.id);
  });

  return (
    <div className="bg-gray-50 rounded-lg p-4 space-y-4">
      <div className="flex flex-wrap gap-4">
        {/* Parent Unit Filter */}
        <div className="min-w-[200px]">
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Parent Unit
          </label>
          <select
            value={filters.parent_id || ""}
            onChange={(e) => updateFilter("parent_id", e.target.value)}
            className="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 text-sm"
          >
            <option value="">All Parent Units</option>
            {parentOrgUnits.map((unit) => (
              <option key={unit.id} value={unit.id}>
                {unit.name}
              </option>
            ))}
          </select>
        </div>

        {/* Status Filter */}
        <div className="min-w-[150px]">
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Status
          </label>
          <select
            value={filters.is_active === undefined ? "" : filters.is_active.toString()}
            onChange={(e) => updateFilter("is_active", e.target.value)}
            className="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 text-sm"
          >
            {STATUS_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </div>

        {/* Path Prefix Filter */}
        <div className="min-w-[200px] flex-1">
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Path Prefix
          </label>
          <input
            type="text"
            placeholder="Filter by path prefix (e.g., /Engineering)..."
            value={filters.path_prefix || ""}
            onChange={(e) => updateFilter("path_prefix", e.target.value)}
            className="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 text-sm"
          />
        </div>
      </div>

      {/* Clear Filters */}
      {hasActiveFilters && (
        <div className="flex justify-between items-center pt-2 border-t border-gray-200">
          <div className="text-sm text-gray-600">
            {Object.keys(filters).length} filter{Object.keys(filters).length !== 1 ? "s" : ""} applied
          </div>
          <button
            onClick={clearFilters}
            className="text-sm text-blue-600 hover:text-blue-800 font-medium"
          >
            Clear all filters
          </button>
        </div>
      )}
    </div>
  );
}