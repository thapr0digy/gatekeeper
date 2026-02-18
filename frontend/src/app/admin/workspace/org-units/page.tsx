"use client";

import { useState, useEffect } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getWorkspaceOrgUnits } from "@/lib/api";
import { OrgUnitList } from "@/components/workspace";
import type { WorkspaceOrgUnit } from "@/lib/types";

export default function WorkspaceOrgUnitsPage() {
  const [orgUnits, setOrgUnits] = useState<WorkspaceOrgUnit[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function load() {
      const resp = await getWorkspaceOrgUnits();
      if (resp.error) {
        setError(resp.error);
      } else if (resp.data) {
        setOrgUnits(resp.data);
      }
      setLoading(false);
    }
    load();
  }, []);

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Organizational Structure
          </h1>
          <p className="text-sm text-slate-500">
            Google Workspace organizational units synced from directory
          </p>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        <OrgUnitList
          orgUnits={orgUnits}
          loading={loading}
        />
      </div>
    </ProtectedLayout>
  );
}
