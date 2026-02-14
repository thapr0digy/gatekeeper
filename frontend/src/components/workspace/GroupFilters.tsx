"use client";

import { WorkspaceGroupFilter } from "@/lib/types";

interface GroupFiltersProps {
  filters: WorkspaceGroupFilter;
  onFiltersChange: (filters: WorkspaceGroupFilter) => void;
}

const GROUP_TYPE_OPTIONS = [
  { value: "", label: "All Types" },
  { value: "user", label: "User Groups" },
  { value: "security", label: "Security Groups" },
  { value: "distribution", label: "Distribution Lists" },
];

const STATUS_OPTIONS = [
  { value: "", label: "All Status" },
  { value: "true", label: "Active" },
  { value: "false", label: "Inactive" },
];

export function GroupFilters({ filters, onFiltersChange }: GroupFiltersProps) {
  const updateFilter = (key: keyof WorkspaceGroupFilter, value: string) => {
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

  return (
    <div className="bg-gray-50 rounded-lg p-4 space-y-4">
      <div className="flex flex-wrap gap-4">
        {/* Group Type Filter */}
        <div className="min-w-[150px]">
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Group Type
          </label>
          <select
            value={filters.group_type || ""}
            onChange={(e) => updateFilter("group_type", e.target.value)}
            className="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 text-sm"
          >
            {GROUP_TYPE_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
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

        {/* Email Filter */}
        <div className="min-w-[200px] flex-1">
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Email Domain
          </label>
          <input
            type="text"
            placeholder="Filter by email domain..."
            value={filters.email || ""}
            onChange={(e) => updateFilter("email", e.target.value)}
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