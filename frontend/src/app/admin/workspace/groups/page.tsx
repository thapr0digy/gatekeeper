"use client";

import { useState, useEffect } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { getWorkspaceGroups, getGroupMembers } from "@/lib/api";
import { GroupList } from "@/components/workspace";
import type { WorkspaceGroup, WorkspaceGroupMember } from "@/lib/types";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";

export default function WorkspaceGroupsPage() {
  const [groups, setGroups] = useState<WorkspaceGroup[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedGroup, setSelectedGroup] = useState<WorkspaceGroup | null>(null);
  const [members, setMembers] = useState<WorkspaceGroupMember[]>([]);
  const [membersLoading, setMembersLoading] = useState(false);

  useEffect(() => {
    async function load() {
      const resp = await getWorkspaceGroups();
      if (resp.error) {
        setError(resp.error);
      } else if (resp.data) {
        setGroups(resp.data);
      }
      setLoading(false);
    }
    load();
  }, []);

  async function handleGroupSelect(group: WorkspaceGroup) {
    setSelectedGroup(group);
    setMembersLoading(true);
    const resp = await getGroupMembers(group.id);
    if (resp.data) {
      setMembers(resp.data);
    }
    setMembersLoading(false);
  }

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Workspace Groups
          </h1>
          <p className="text-sm text-slate-500">
            Google Workspace groups synced from directory
          </p>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        <GroupList
          groups={groups}
          loading={loading}
          onGroupSelect={handleGroupSelect}
        />

        <Dialog open={!!selectedGroup} onOpenChange={() => setSelectedGroup(null)}>
          <DialogContent className="max-w-lg">
            <DialogHeader>
              <DialogTitle>{selectedGroup?.name}</DialogTitle>
              <p className="text-sm text-slate-500 font-mono">{selectedGroup?.email}</p>
            </DialogHeader>

            <div className="space-y-4">
              <div className="flex items-center gap-2 text-sm">
                <span className="text-slate-500">Type:</span>
                <Badge variant="secondary">{selectedGroup?.group_type}</Badge>
                <span className="text-slate-500 ml-2">Status:</span>
                <Badge variant={selectedGroup?.is_active ? "default" : "outline"}>
                  {selectedGroup?.is_active ? "Active" : "Inactive"}
                </Badge>
              </div>

              {selectedGroup?.description && (
                <p className="text-sm text-slate-600">{selectedGroup.description}</p>
              )}

              <div>
                <h3 className="text-sm font-medium text-slate-900 mb-2">
                  Members ({membersLoading ? "..." : members.length})
                </h3>
                {membersLoading ? (
                  <div className="space-y-2">
                    {[1, 2, 3].map((i) => (
                      <Skeleton key={i} className="h-8 w-full" />
                    ))}
                  </div>
                ) : members.length === 0 ? (
                  <p className="text-sm text-slate-400">No members found</p>
                ) : (
                  <div className="space-y-1 max-h-64 overflow-y-auto">
                    {members.map((m) => (
                      <div
                        key={m.id}
                        className="flex items-center justify-between py-1.5 px-2 rounded text-sm hover:bg-slate-50"
                      >
                        <span className="text-slate-700">
                          {m.user
                            ? `${m.user.first_name} ${m.user.last_name}`
                            : m.user_id}
                        </span>
                        <Badge variant="outline" className="text-xs">
                          {m.member_type}
                        </Badge>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </div>
          </DialogContent>
        </Dialog>
      </div>
    </ProtectedLayout>
  );
}
