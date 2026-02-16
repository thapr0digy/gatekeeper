"use client";

import { Button } from "@/components/ui/button";

interface ViewToggleProps {
  view: "table" | "hierarchy";
  onViewChange: (view: "table" | "hierarchy") => void;
}

export function ViewToggle({ view, onViewChange }: ViewToggleProps) {
  return (
    <div className="inline-flex rounded-md" role="group">
      <Button
        variant={view === "table" ? "default" : "outline"}
        size="sm"
        onClick={() => onViewChange("table")}
        className="rounded-r-none"
      >
        Table View
      </Button>
      <Button
        variant={view === "hierarchy" ? "default" : "outline"}
        size="sm"
        onClick={() => onViewChange("hierarchy")}
        className="rounded-l-none border-l-0"
      >
        Hierarchy View
      </Button>
    </div>
  );
}
