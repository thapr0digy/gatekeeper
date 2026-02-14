"use client";

interface ViewToggleProps {
  view: "table" | "hierarchy";
  onViewChange: (view: "table" | "hierarchy") => void;
}

export function ViewToggle({ view, onViewChange }: ViewToggleProps) {
  return (
    <div className="inline-flex rounded-md shadow-sm" role="group">
      <button
        type="button"
        onClick={() => onViewChange("table")}
        className={`px-4 py-2 text-sm font-medium rounded-l-md border ${
          view === "table"
            ? "bg-blue-600 text-white border-blue-600"
            : "bg-white text-gray-700 border-gray-300 hover:bg-gray-50"
        }`}
      >
        Table View
      </button>
      <button
        type="button"
        onClick={() => onViewChange("hierarchy")}
        className={`px-4 py-2 text-sm font-medium rounded-r-md border-t border-b border-r ${
          view === "hierarchy"
            ? "bg-blue-600 text-white border-blue-600"
            : "bg-white text-gray-700 border-gray-300 hover:bg-gray-50"
        }`}
      >
        Hierarchy View
      </button>
    </div>
  );
}
