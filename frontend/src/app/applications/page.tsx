"use client";

import { useEffect, useState, useCallback } from "react";
import Link from "next/link";
import { ProtectedLayout } from "@/components/protected-layout";
import {
  getApplications,
  getRoles,
  getUsers,
  createApplication,
  updateApplication,
  deleteApplication,
  createRole,
  updateRole as updateRoleApi,
  getApplicationGroupMappings,
  getWorkspaceGroups,
} from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  Application,
  Role,
  User,
  CriticalityLevel,
  DataSensitivity,
  ToolType,
  BusinessCriticality,
  ApplicationGroupMapping,
  WorkspaceGroup,
  TOOL_TYPE_OPTIONS,
  DATA_SENSITIVITY_OPTIONS,
  BUSINESS_CRITICALITY_OPTIONS,
  calculateCriticality
} from "@/lib/types";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";
import {
  MoreHorizontal,
  ChevronDown,
  ChevronUp,
  Pencil,
  Trash2,
  Plus,
  Loader2,
} from "lucide-react";

const appTypeLabels: Record<Application["app_type"], string> = {
  github: "GitHub",
  custom: "Custom",
  google_workspace: "Google Workspace",
};

interface RoleEntry {
  name: string;
  description: string;
  google_group_email: string;
}

const emptyRole = (): RoleEntry => ({
  name: "",
  description: "",
  google_group_email: "",
});

export default function ApplicationsPage() {
  const { user } = useAuth();
  const [applications, setApplications] = useState<Application[]>([]);
  const [roles, setRoles] = useState<Record<string, Role[]>>({});
  const [loading, setLoading] = useState(true);
  const [expandedApp, setExpandedApp] = useState<string | null>(null);

  // Modal state
  const [showModal, setShowModal] = useState(false);
  const [appName, setAppName] = useState("");
  const [ownerIds, setOwnerIds] = useState<string[]>([]);
  const [requiresApproval, setRequiresApproval] = useState(true);
  const [roleEntries, setRoleEntries] = useState<RoleEntry[]>([emptyRole()]);
  const [allUsers, setAllUsers] = useState<User[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  // Three-factor classification state (create modal)
  const [dataSensitivity, setDataSensitivity] = useState<DataSensitivity[]>(["none"]);
  const [toolType, setToolType] = useState<ToolType>("external");
  const [businessCriticality, setBusinessCriticality] = useState<BusinessCriticality>("important");

  // Edit modal state
  const [showEditModal, setShowEditModal] = useState(false);
  const [editingApp, setEditingApp] = useState<Application | null>(null);
  const [editName, setEditName] = useState("");
  const [editDescription, setEditDescription] = useState("");
  const [editOwnerIds, setEditOwnerIds] = useState<string[]>([]);
  const [editRequiresApproval, setEditRequiresApproval] = useState(true);
  const [editIsActive, setEditIsActive] = useState(true);
  const [editSubmitting, setEditSubmitting] = useState(false);
  const [editError, setEditError] = useState("");

  // Edit modal three-factor classification state
  const [editDataSensitivity, setEditDataSensitivity] = useState<DataSensitivity[]>(["none"]);
  const [editToolType, setEditToolType] = useState<ToolType>("external");
  const [editBusinessCriticality, setEditBusinessCriticality] = useState<BusinessCriticality>("important");

  // Delete confirmation state
  const [showDeleteModal, setShowDeleteModal] = useState(false);
  const [deletingApp, setDeletingApp] = useState<Application | null>(null);
  const [deleteSubmitting, setDeleteSubmitting] = useState(false);
  const [deleteError, setDeleteError] = useState("");

  // Group mapping state
  const [groupMappings, setGroupMappings] = useState<Record<string, ApplicationGroupMapping[]>>({});
  const [workspaceGroups, setWorkspaceGroups] = useState<WorkspaceGroup[]>([]);

  // Role edit modal state
  const [showRoleEditModal, setShowRoleEditModal] = useState(false);
  const [editingRole, setEditingRole] = useState<Role | null>(null);
  const [editRoleName, setEditRoleName] = useState("");
  const [editRoleDescription, setEditRoleDescription] = useState("");
  const [editRoleGroupEmail, setEditRoleGroupEmail] = useState("");
  const [editRoleSubmitting, setEditRoleSubmitting] = useState(false);
  const [editRoleError, setEditRoleError] = useState("");

  const fetchApplications = useCallback(async () => {
    const response = await getApplications();
    if (response.data) {
      setApplications(response.data.sort((a, b) => a.name.localeCompare(b.name)));
    }
    setLoading(false);
  }, []);

  useEffect(() => {
    fetchApplications();
  }, [fetchApplications]);

  const loadRoles = async (appId: string) => {
    if (roles[appId]) {
      setExpandedApp(expandedApp === appId ? null : appId);
      return;
    }
    const [rolesResp, mappingsResp] = await Promise.all([
      getRoles(appId),
      user?.is_admin ? getApplicationGroupMappings(appId) : Promise.resolve({ data: [] as ApplicationGroupMapping[] }),
    ]);
    if (rolesResp.data) {
      setRoles((prev) => ({ ...prev, [appId]: rolesResp.data! }));
    }
    if (mappingsResp.data) {
      setGroupMappings((prev) => ({ ...prev, [appId]: mappingsResp.data! }));
    }
    setExpandedApp(appId);
  };

  const openModal = async () => {
    setShowModal(true);
    const promises: Promise<unknown>[] = [];
    if (allUsers.length === 0) {
      promises.push(getUsers(1, 100).then((resp) => {
        if (resp.data) setAllUsers(resp.data.data);
      }));
    }
    promises.push(loadWorkspaceGroups());
    await Promise.all(promises);
  };

  const resetModal = () => {
    setShowModal(false);
    setAppName("");
    setOwnerIds([]);
    setRequiresApproval(true);
    setRoleEntries([emptyRole()]);
    setError("");
    // Reset three-factor classification
    setDataSensitivity(["none"]);
    setToolType("external");
    setBusinessCriticality("important");
  };

  const updateRoleEntry = (index: number, field: keyof RoleEntry, value: string) => {
    setRoleEntries((prev) =>
      prev.map((r, i) => (i === index ? { ...r, [field]: value } : r))
    );
  };

  const removeRole = (index: number) => {
    setRoleEntries((prev) => prev.filter((_, i) => i !== index));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setError("");

    const validRoles = roleEntries.filter((r) => r.name.trim());
    if (validRoles.length === 0) {
      setError("At least one role with a name is required.");
      setSubmitting(false);
      return;
    }

    // Create application with multiple owners
    const appResp = await createApplication({
      name: appName,
      app_type: "custom",
      owner_ids: ownerIds,
      requires_approval: requiresApproval,
      data_sensitivity: dataSensitivity[0] || "none", // Use first selected item
      tool_type: toolType,
      business_criticality: businessCriticality,
    });

    if (appResp.error || !appResp.data) {
      setError(appResp.error || "Failed to create application");
      setSubmitting(false);
      return;
    }

    const appId = appResp.data.id;

    // Create roles sequentially
    for (const role of validRoles) {
      const roleResp = await createRole({
        application_id: appId,
        name: role.name.trim(),
        description: role.description.trim() || undefined,
        google_group_email: role.google_group_email || undefined,
      });
      if (roleResp.error) {
        setError(`Application created but failed to add role "${role.name}": ${roleResp.error}`);
        setSubmitting(false);
        await fetchApplications();
        return;
      }
    }

    resetModal();
    setSubmitting(false);
    await fetchApplications();
  };

  const toggleOwner = (userId: string) => {
    setOwnerIds((prev) =>
      prev.includes(userId)
        ? prev.filter((id) => id !== userId)
        : [...prev, userId]
    );
  };

  const toggleDataSensitivity = (dataSensitivity: DataSensitivity) => {
    setDataSensitivity((prev) => {
      // Remove "none" when adding other options
      const filteredPrev = dataSensitivity !== "none" ? prev.filter((s) => s !== "none") : prev;

      if (filteredPrev.includes(dataSensitivity)) {
        const newSensitivity = filteredPrev.filter((s) => s !== dataSensitivity);
        // If nothing selected, default to "none"
        return newSensitivity.length > 0 ? newSensitivity : ["none"];
      } else {
        return [...filteredPrev, dataSensitivity];
      }
    });
  };

  const toggleEditDataSensitivity = (dataSensitivity: DataSensitivity) => {
    setEditDataSensitivity((prev) => {
      // Remove "none" when adding other options
      const filteredPrev = dataSensitivity !== "none" ? prev.filter((s) => s !== "none") : prev;

      if (filteredPrev.includes(dataSensitivity)) {
        const newSensitivity = filteredPrev.filter((s) => s !== dataSensitivity);
        // If nothing selected, default to "none"
        return newSensitivity.length > 0 ? newSensitivity : ["none"];
      } else {
        return [...filteredPrev, dataSensitivity];
      }
    });
  };

  const toggleEditOwner = (userId: string) => {
    setEditOwnerIds((prev) =>
      prev.includes(userId)
        ? prev.filter((id) => id !== userId)
        : [...prev, userId]
    );
  };

  const loadWorkspaceGroups = async () => {
    if (workspaceGroups.length > 0) return;
    const resp = await getWorkspaceGroups();
    if (resp.data) {
      setWorkspaceGroups(resp.data);
    }
  };

  const openRoleEditModal = async (role: Role, appId: string) => {
    setEditingRole(role);
    setEditRoleName(role.name);
    setEditRoleDescription(role.description || "");
    setEditRoleError("");

    // Find current group mapping for this role
    const mapping = groupMappings[appId]?.find((m) => m.role_id === role.id);
    setEditRoleGroupEmail(mapping?.google_group_email || "");

    setShowRoleEditModal(true);
    await loadWorkspaceGroups();
  };

  const resetRoleEditModal = () => {
    setShowRoleEditModal(false);
    setEditingRole(null);
    setEditRoleName("");
    setEditRoleDescription("");
    setEditRoleGroupEmail("");
    setEditRoleError("");
  };

  const handleRoleEditSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingRole) return;

    setEditRoleSubmitting(true);
    setEditRoleError("");

    const resp = await updateRoleApi(editingRole.id, {
      name: editRoleName,
      description: editRoleDescription,
      google_group_email: editRoleGroupEmail,
    });

    if (resp.error) {
      setEditRoleError(resp.error);
      setEditRoleSubmitting(false);
      return;
    }

    // Refresh roles and mappings for this app
    const appId = editingRole.application_id;
    const [rolesResp, mappingsResp] = await Promise.all([
      getRoles(appId),
      getApplicationGroupMappings(appId),
    ]);
    if (rolesResp.data) {
      setRoles((prev) => ({ ...prev, [appId]: rolesResp.data! }));
    }
    if (mappingsResp.data) {
      setGroupMappings((prev) => ({ ...prev, [appId]: mappingsResp.data! }));
    }

    resetRoleEditModal();
    setEditRoleSubmitting(false);
  };

  const openEditModal = async (app: Application) => {
    setEditingApp(app);
    setEditName(app.name);
    setEditDescription(app.description || "");
    setEditOwnerIds(app.owner_ids || []);
    setEditRequiresApproval(app.requires_approval);
    setEditIsActive(app.is_active);

    // Set three-factor classification fields
    setEditDataSensitivity(app.data_sensitivity ? [app.data_sensitivity] : ["none"]);
    setEditToolType(app.tool_type || "external");
    setEditBusinessCriticality(app.business_criticality || "important");

    setEditError("");
    setShowEditModal(true);

    if (allUsers.length === 0) {
      const resp = await getUsers(1, 100);
      if (resp.data) {
        setAllUsers(resp.data.data);
      }
    }
  };

  const resetEditModal = () => {
    setShowEditModal(false);
    setEditingApp(null);
    setEditName("");
    setEditDescription("");
    setEditOwnerIds([]);
    setEditRequiresApproval(true);
    setEditIsActive(true);

    // Reset three-factor classification fields
    setEditDataSensitivity(["none"]);
    setEditToolType("external");
    setEditBusinessCriticality("important");

    setEditError("");
  };

  const openDeleteModal = (app: Application) => {
    setDeletingApp(app);
    setDeleteError("");
    setShowDeleteModal(true);
  };

  const resetDeleteModal = () => {
    setShowDeleteModal(false);
    setDeletingApp(null);
    setDeleteError("");
  };

  const handleDeleteSubmit = async () => {
    if (!deletingApp) return;

    setDeleteSubmitting(true);
    setDeleteError("");

    const resp = await deleteApplication(deletingApp.id);

    if (resp.error) {
      setDeleteError(resp.error);
      setDeleteSubmitting(false);
      return;
    }

    resetDeleteModal();
    setDeleteSubmitting(false);
    await fetchApplications();
  };

  const handleEditSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingApp) return;

    setEditSubmitting(true);
    setEditError("");

    const resp = await updateApplication(editingApp.id, {
      name: editName,
      description: editDescription || undefined,
      owner_ids: editOwnerIds,
      requires_approval: editRequiresApproval,
      is_active: editIsActive,
      // Three-factor classification fields (criticality_level auto-derived by backend)
      data_sensitivity: editDataSensitivity[0] || "none", // Use first selected item
      tool_type: editToolType,
      business_criticality: editBusinessCriticality,
    });

    if (resp.error) {
      setEditError(resp.error);
      setEditSubmitting(false);
      return;
    }

    resetEditModal();
    setEditSubmitting(false);
    await fetchApplications();
  };

  const criticalityBadgeClass: Record<CriticalityLevel, string> = {
    critical: "bg-red-100 text-red-800",
    sensitive: "bg-orange-100 text-orange-800",
    standard: "bg-green-100 text-green-800",
  };

  const criticalityLabel: Record<CriticalityLevel, string> = {
    critical: "Critical",
    sensitive: "Sensitive",
    standard: "Standard",
  };

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        {/* Page Header */}
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
              Applications
            </h1>
            <p className="text-sm text-slate-500">
              Browse available applications and their roles
            </p>
          </div>
          {user?.is_admin && (
            <Button variant="default" onClick={openModal}>
              <Plus className="h-4 w-4" />
              Add Application
            </Button>
          )}
        </div>

        {/* Application List */}
        {loading ? (
          <div className="flex items-center justify-center py-12">
            <Loader2 className="h-8 w-8 animate-spin text-indigo-600" />
          </div>
        ) : applications.length === 0 ? (
          <div className="text-center py-12 text-slate-500">
            No applications configured
          </div>
        ) : (
          <div className="space-y-4">
            {applications.map((app) => (
              <Card key={app.id} className="overflow-hidden">
                <CardContent className="p-0">
                  <div className="px-4 py-3 flex items-center justify-between hover:bg-slate-50 transition-colors">
                    <button
                      onClick={() => loadRoles(app.id)}
                      className="flex items-center gap-3 flex-1 text-left"
                    >
                      <div className="w-10 h-10 rounded-lg bg-indigo-100 flex items-center justify-center text-indigo-600 font-bold text-sm shrink-0">
                        {app.name.charAt(0).toUpperCase()}
                      </div>
                      <div className="min-w-0">
                        <div className="flex items-center gap-2 flex-wrap">
                          <h3 className="font-medium text-slate-900">
                            {app.name}
                          </h3>
                          {app.criticality_level && (
                            <Badge
                              variant="secondary"
                              className={cn(
                                "border-transparent",
                                criticalityBadgeClass[app.criticality_level] || criticalityBadgeClass.standard
                              )}
                            >
                              {criticalityLabel[app.criticality_level] || "Standard"}
                            </Badge>
                          )}
                          {!app.is_active && (
                            <Badge
                              variant="secondary"
                              className="bg-slate-100 text-slate-600 border-transparent"
                            >
                              Inactive
                            </Badge>
                          )}
                        </div>
                        <p className="text-sm text-slate-500 truncate">
                          {appTypeLabels[app.app_type]}
                          {app.description && ` \u2022 ${app.description}`}
                        </p>
                      </div>
                    </button>

                    <div className="flex items-center gap-1 shrink-0">
                      {user?.is_admin && (
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button
                              variant="ghost"
                              size="icon"
                              className="h-8 w-8 text-slate-400 hover:text-slate-600"
                            >
                              <MoreHorizontal className="h-4 w-4" />
                              <span className="sr-only">Actions</span>
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuItem
                              onClick={() => openEditModal(app)}
                            >
                              <Pencil className="h-4 w-4" />
                              Edit
                            </DropdownMenuItem>
                            <DropdownMenuItem
                              onClick={() => openDeleteModal(app)}
                              className="text-red-600 focus:text-red-600"
                            >
                              <Trash2 className="h-4 w-4" />
                              Delete
                            </DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      )}
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8 text-slate-400"
                        onClick={() => loadRoles(app.id)}
                      >
                        {expandedApp === app.id ? (
                          <ChevronUp className="h-4 w-4" />
                        ) : (
                          <ChevronDown className="h-4 w-4" />
                        )}
                      </Button>
                    </div>
                  </div>

                  {/* Expanded Roles Section */}
                  {expandedApp === app.id && (
                    <div className="border-t border-slate-200 bg-slate-50 p-4">
                      {roles[app.id]?.length === 0 ? (
                        <p className="text-sm text-slate-500">
                          No roles available
                        </p>
                      ) : (
                        <div className="space-y-2">
                          {roles[app.id]?.map((role) => {
                            const mapping = groupMappings[app.id]?.find((m) => m.role_id === role.id);
                            return (
                              <div
                                key={role.id}
                                className="flex items-center justify-between p-3 bg-white rounded-md border border-slate-100"
                              >
                                <div>
                                  <div className="flex items-center gap-2">
                                    <p className="font-medium text-slate-900">
                                      {role.name}
                                    </p>
                                    {mapping && (
                                      <Badge variant="outline" className="text-xs font-normal">
                                        {mapping.google_group_email}
                                      </Badge>
                                    )}
                                  </div>
                                  {role.description && (
                                    <p className="text-sm text-slate-500">
                                      {role.description}
                                    </p>
                                  )}
                                </div>
                                <div className="flex items-center gap-2">
                                  {user?.is_admin && (
                                    <Button
                                      variant="ghost"
                                      size="icon"
                                      className="h-8 w-8 text-slate-400 hover:text-slate-600"
                                      onClick={() => openRoleEditModal(role, app.id)}
                                    >
                                      <Pencil className="h-3.5 w-3.5" />
                                      <span className="sr-only">Edit role</span>
                                    </Button>
                                  )}
                                  <Button variant="default" size="sm" asChild>
                                    <Link
                                      href={`/requests/new?app=${app.id}&role=${role.id}`}
                                    >
                                      Request
                                    </Link>
                                  </Button>
                                </div>
                              </div>
                            );
                          })}
                        </div>
                      )}
                    </div>
                  )}
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </div>

      {/* Edit Application Modal */}
      <Dialog open={showEditModal && !!editingApp} onOpenChange={(open) => { if (!open) resetEditModal(); }}>
        <DialogContent className="max-w-lg max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Edit Application</DialogTitle>
            <DialogDescription>
              Update the application configuration and risk classification.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleEditSubmit} className="space-y-4">
            {editError && (
              <div className="text-sm text-red-600 bg-red-50 p-3 rounded-md">
                {editError}
              </div>
            )}

            {/* Name */}
            <div className="space-y-2">
              <Label htmlFor="edit-name">
                Name <span className="text-red-500">*</span>
              </Label>
              <Input
                id="edit-name"
                type="text"
                required
                value={editName}
                onChange={(e) => setEditName(e.target.value)}
              />
            </div>

            {/* Description */}
            <div className="space-y-2">
              <Label htmlFor="edit-description">Description</Label>
              <Textarea
                id="edit-description"
                rows={2}
                value={editDescription}
                onChange={(e) => setEditDescription(e.target.value)}
              />
            </div>

            {/* Tool Type */}
            <div className="space-y-2">
              <Label htmlFor="edit-tool-type">Tool Type</Label>
              <select
                id="edit-tool-type"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value={editToolType}
                onChange={(e) => setEditToolType(e.target.value as ToolType)}
              >
                {TOOL_TYPE_OPTIONS.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
            </div>

            {/* Data Sensitivity */}
            <div className="space-y-2">
              <Label htmlFor="edit-data-sensitivity">
                Data Sensitivity
                <span className="text-xs text-slate-500 font-normal ml-1">(select all that apply)</span>
              </Label>
              <select
                id="edit-data-sensitivity"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value=""
                onChange={(e) => {
                  if (e.target.value) toggleEditDataSensitivity(e.target.value as DataSensitivity);
                }}
              >
                <option value="">Select data sensitivity...</option>
                {DATA_SENSITIVITY_OPTIONS
                  .filter((option) => !editDataSensitivity.includes(option.value))
                  .map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
              </select>
              {editDataSensitivity.length > 0 && editDataSensitivity[0] !== "none" && (
                <div className="flex flex-wrap gap-2 mt-2">
                  {editDataSensitivity.map((sensitivity) => {
                    const option = DATA_SENSITIVITY_OPTIONS.find((opt) => opt.value === sensitivity);
                    return (
                      <span
                        key={sensitivity}
                        className="inline-flex items-center gap-1 bg-indigo-100 text-indigo-800 text-xs px-2 py-1 rounded-full"
                      >
                        {option?.label}
                        <button
                          type="button"
                          onClick={() => toggleEditDataSensitivity(sensitivity)}
                          className="hover:text-indigo-600"
                        >
                          &times;
                        </button>
                      </span>
                    );
                  })}
                </div>
              )}
            </div>

            {/* Business Criticality */}
            <div className="space-y-2">
              <Label htmlFor="edit-business-criticality">Business Impact</Label>
              <select
                id="edit-business-criticality"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value={editBusinessCriticality}
                onChange={(e) => setEditBusinessCriticality(e.target.value as BusinessCriticality)}
              >
                {BUSINESS_CRITICALITY_OPTIONS.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
              <p className="text-xs text-slate-500">
                {BUSINESS_CRITICALITY_OPTIONS.find(opt => opt.value === editBusinessCriticality)?.description}
              </p>
            </div>

            {/* Real-time Criticality Preview */}
            <div className="p-4 bg-indigo-50 border border-indigo-200 rounded-md">
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium text-indigo-900">
                  Derived Criticality:
                </span>
                <Badge
                  variant="secondary"
                  className={cn(
                    "border-transparent font-medium",
                    criticalityBadgeClass[
                      calculateCriticality(editDataSensitivity[0] || "none", editToolType, editBusinessCriticality).level
                    ]
                  )}
                >
                  {calculateCriticality(editDataSensitivity[0] || "none", editToolType, editBusinessCriticality).level.charAt(0).toUpperCase() +
                   calculateCriticality(editDataSensitivity[0] || "none", editToolType, editBusinessCriticality).level.slice(1)}
                </Badge>
              </div>
            </div>

            {/* System Owner(s) */}
            <div className="space-y-2">
              <Label htmlFor="edit-owners">
                System Owner(s)
                <span className="text-xs text-slate-500 font-normal ml-1">(select all that apply)</span>
              </Label>
              {allUsers.length === 0 ? (
                <p className="text-sm text-slate-400">Loading users...</p>
              ) : (
                <>
                  <select
                    id="edit-owners"
                    className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                    value=""
                    onChange={(e) => {
                      if (e.target.value) toggleEditOwner(e.target.value);
                    }}
                  >
                    <option value="">Select a user...</option>
                    {allUsers
                      .filter((u) => !editOwnerIds.includes(u.id))
                      .sort((a, b) => a.email.localeCompare(b.email))
                      .map((u) => (
                        <option key={u.id} value={u.id}>
                          {u.email}
                        </option>
                      ))}
                  </select>
                  {editOwnerIds.length > 0 && (
                    <div className="flex flex-wrap gap-2 mt-2">
                      {editOwnerIds.map((id) => {
                        const u = allUsers.find((u) => u.id === id);
                        return (
                          <span
                            key={id}
                            className="inline-flex items-center gap-1 bg-indigo-100 text-indigo-800 text-xs px-2 py-1 rounded-full"
                          >
                            {u?.first_name ? `${u.first_name} ${u.last_name}` : u?.email}
                            <button
                              type="button"
                              onClick={() => toggleEditOwner(id)}
                              className="hover:text-indigo-600"
                            >
                              &times;
                            </button>
                          </span>
                        );
                      })}
                    </div>
                  )}
                </>
              )}
            </div>

            {/* Requires Approval */}
            <div className="flex items-center gap-2">
              <Checkbox
                id="edit-requires-approval"
                checked={editRequiresApproval}
                onCheckedChange={(checked) => setEditRequiresApproval(checked === true)}
              />
              <Label htmlFor="edit-requires-approval" className="text-sm font-normal text-slate-700">
                Requires manager approval
              </Label>
            </div>

            {/* Is Active */}
            <div className="flex items-center gap-2">
              <Checkbox
                id="edit-is-active"
                checked={editIsActive}
                onCheckedChange={(checked) => setEditIsActive(checked === true)}
              />
              <Label htmlFor="edit-is-active" className="text-sm font-normal text-slate-700">
                Active (users can request access)
              </Label>
            </div>

            {/* Actions */}
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={resetEditModal}
              >
                Cancel
              </Button>
              <Button
                type="submit"
                disabled={editSubmitting}
              >
                {editSubmitting ? "Saving..." : "Save Changes"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation Modal */}
      <Dialog open={showDeleteModal && !!deletingApp} onOpenChange={(open) => { if (!open) resetDeleteModal(); }}>
        <DialogContent className="max-w-md">
          <DialogHeader>
            <DialogTitle>Delete Application</DialogTitle>
            <DialogDescription>
              This action is permanent and cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            {deleteError && (
              <div className="text-sm text-red-600 bg-red-50 p-3 rounded-md">
                {deleteError}
              </div>
            )}

            <div className="text-sm text-slate-600">
              <p>Are you sure you want to delete this application?</p>
              <p className="font-medium text-slate-900 mt-2">
                &ldquo;{deletingApp?.name}&rdquo;
              </p>
              <p className="text-red-600 mt-2">
                All associated roles and access requests will also be deleted.
              </p>
            </div>

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={resetDeleteModal}
                disabled={deleteSubmitting}
              >
                Cancel
              </Button>
              <Button
                variant="destructive"
                onClick={handleDeleteSubmit}
                disabled={deleteSubmitting}
              >
                {deleteSubmitting ? "Deleting..." : "Delete Application"}
              </Button>
            </DialogFooter>
          </div>
        </DialogContent>
      </Dialog>

      {/* Add Application Modal */}
      <Dialog open={showModal} onOpenChange={(open) => { if (!open) resetModal(); }}>
        <DialogContent className="max-w-2xl max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Add Application</DialogTitle>
            <DialogDescription>
              Register a new application with risk classification and roles.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleSubmit} className="space-y-5">
            {error && (
              <div className="text-sm text-red-600 bg-red-50 p-3 rounded-md">
                {error}
              </div>
            )}

            {/* App Name */}
            <div className="space-y-2">
              <Label htmlFor="create-name">
                Application Name <span className="text-red-500">*</span>
              </Label>
              <Input
                id="create-name"
                type="text"
                required
                value={appName}
                onChange={(e) => setAppName(e.target.value)}
              />
            </div>

            {/* Tool Type */}
            <div className="space-y-2">
              <Label htmlFor="create-tool-type">
                Tool Type <span className="text-red-500">*</span>
              </Label>
              <select
                id="create-tool-type"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value={toolType}
                onChange={(e) => setToolType(e.target.value as ToolType)}
              >
                {TOOL_TYPE_OPTIONS.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
            </div>

            {/* Data Sensitivity */}
            <div className="space-y-2">
              <Label htmlFor="create-data-sensitivity">
                Data Sensitivity <span className="text-red-500">*</span>
                <span className="text-xs text-slate-500 font-normal ml-1">(select all that apply)</span>
              </Label>
              <select
                id="create-data-sensitivity"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value=""
                onChange={(e) => {
                  if (e.target.value) toggleDataSensitivity(e.target.value as DataSensitivity);
                }}
              >
                <option value="">Select data sensitivity...</option>
                {DATA_SENSITIVITY_OPTIONS
                  .filter((option) => !dataSensitivity.includes(option.value))
                  .map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
              </select>
              {dataSensitivity.length > 0 && dataSensitivity[0] !== "none" && (
                <div className="flex flex-wrap gap-2 mt-2">
                  {dataSensitivity.map((sensitivity) => {
                    const option = DATA_SENSITIVITY_OPTIONS.find((opt) => opt.value === sensitivity);
                    return (
                      <span
                        key={sensitivity}
                        className="inline-flex items-center gap-1 bg-indigo-100 text-indigo-800 text-xs px-2 py-1 rounded-full"
                      >
                        {option?.label}
                        <button
                          type="button"
                          onClick={() => toggleDataSensitivity(sensitivity)}
                          className="hover:text-indigo-600"
                        >
                          &times;
                        </button>
                      </span>
                    );
                  })}
                </div>
              )}
            </div>

            {/* Business Criticality */}
            <div className="space-y-2">
              <Label htmlFor="create-business-criticality">
                Business Impact <span className="text-red-500">*</span>
              </Label>
              <select
                id="create-business-criticality"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value={businessCriticality}
                onChange={(e) => setBusinessCriticality(e.target.value as BusinessCriticality)}
              >
                {BUSINESS_CRITICALITY_OPTIONS.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
              <p className="text-xs text-slate-500">
                {BUSINESS_CRITICALITY_OPTIONS.find(opt => opt.value === businessCriticality)?.description}
              </p>
            </div>

            {/* Real-time Criticality Preview */}
            <div className="p-4 bg-indigo-50 border border-indigo-200 rounded-md">
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium text-indigo-900">
                  Derived Criticality:
                </span>
                <Badge
                  variant="secondary"
                  className={cn(
                    "border-transparent font-medium",
                    criticalityBadgeClass[
                      calculateCriticality(dataSensitivity[0] || "none", toolType, businessCriticality).level
                    ]
                  )}
                >
                  {calculateCriticality(dataSensitivity[0] || "none", toolType, businessCriticality).level.charAt(0).toUpperCase() +
                   calculateCriticality(dataSensitivity[0] || "none", toolType, businessCriticality).level.slice(1)}
                </Badge>
              </div>
            </div>

            {/* System Owner(s) */}
            <div className="space-y-2">
              <Label htmlFor="create-owners">System Owner(s)</Label>
              {allUsers.length === 0 ? (
                <p className="text-sm text-slate-400">Loading users...</p>
              ) : (
                <>
                  <select
                    id="create-owners"
                    className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                    value=""
                    onChange={(e) => {
                      if (e.target.value) toggleOwner(e.target.value);
                    }}
                  >
                    <option value="">Select a user...</option>
                    {allUsers
                      .filter((u) => !ownerIds.includes(u.id))
                      .sort((a, b) => a.email.localeCompare(b.email))
                      .map((u) => (
                        <option key={u.id} value={u.id}>
                          {u.email}
                        </option>
                      ))}
                  </select>
                  {ownerIds.length > 0 && (
                    <div className="flex flex-wrap gap-2 mt-2">
                      {ownerIds.map((id) => {
                        const u = allUsers.find((u) => u.id === id);
                        return (
                          <span
                            key={id}
                            className="inline-flex items-center gap-1 bg-indigo-100 text-indigo-800 text-xs px-2 py-1 rounded-full"
                          >
                            {u?.first_name ? `${u.first_name} ${u.last_name}` : id}
                            <button
                              type="button"
                              onClick={() => toggleOwner(id)}
                              className="hover:text-indigo-600"
                            >
                              &times;
                            </button>
                          </span>
                        );
                      })}
                    </div>
                  )}
                </>
              )}
            </div>

            {/* Requires Approval */}
            <div className="flex items-center gap-2">
              <Checkbox
                id="create-requires-approval"
                checked={requiresApproval}
                onCheckedChange={(checked) => setRequiresApproval(checked === true)}
              />
              <Label htmlFor="create-requires-approval" className="text-sm font-normal text-slate-700">
                Requires manager approval
              </Label>
            </div>

            {/* Roles */}
            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <Label>
                  Roles <span className="text-red-500">*</span>
                </Label>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="text-indigo-600 hover:text-indigo-800"
                  onClick={() =>
                    setRoleEntries((prev) => [...prev, emptyRole()])
                  }
                >
                  <Plus className="h-3 w-3" />
                  Add Role
                </Button>
              </div>
              <div className="space-y-3">
                {roleEntries.map((role, i) => (
                  <div
                    key={i}
                    className="border border-slate-200 rounded-md p-3 space-y-2 bg-slate-50"
                  >
                    <div className="flex items-center justify-between">
                      <span className="text-xs font-medium text-slate-500">
                        Role {i + 1}
                      </span>
                      {roleEntries.length > 1 && (
                        <button
                          type="button"
                          onClick={() => removeRole(i)}
                          className="text-xs text-red-500 hover:text-red-700"
                        >
                          Remove
                        </button>
                      )}
                    </div>
                    <Input
                      type="text"
                      placeholder="Role name *"
                      value={role.name}
                      onChange={(e) => updateRoleEntry(i, "name", e.target.value)}
                    />
                    <Input
                      type="text"
                      placeholder="Description (optional)"
                      value={role.description}
                      onChange={(e) =>
                        updateRoleEntry(i, "description", e.target.value)
                      }
                    />
                    <select
                      className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                      value={role.google_group_email}
                      onChange={(e) => updateRoleEntry(i, "google_group_email", e.target.value)}
                    >
                      <option value="">Google Group (optional)</option>
                      {workspaceGroups.map((g) => (
                        <option key={g.id} value={g.email}>
                          {g.name} ({g.email})
                        </option>
                      ))}
                    </select>
                  </div>
                ))}
              </div>
            </div>

            {/* Actions */}
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={resetModal}
              >
                Cancel
              </Button>
              <Button
                type="submit"
                disabled={submitting}
              >
                {submitting ? "Creating..." : "Create Application"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
      {/* Role Edit Modal */}
      <Dialog open={showRoleEditModal && !!editingRole} onOpenChange={(open) => { if (!open) resetRoleEditModal(); }}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>Edit Role</DialogTitle>
            <DialogDescription>
              Update the role details and Google Group mapping.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleRoleEditSubmit} className="space-y-4">
            {editRoleError && (
              <div className="text-sm text-red-600 bg-red-50 p-3 rounded-md">
                {editRoleError}
              </div>
            )}

            <div className="space-y-2">
              <Label htmlFor="role-edit-name">
                Name <span className="text-red-500">*</span>
              </Label>
              <Input
                id="role-edit-name"
                type="text"
                required
                value={editRoleName}
                onChange={(e) => setEditRoleName(e.target.value)}
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="role-edit-description">Description</Label>
              <Input
                id="role-edit-description"
                type="text"
                value={editRoleDescription}
                onChange={(e) => setEditRoleDescription(e.target.value)}
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="role-edit-group">Google Group</Label>
              <select
                id="role-edit-group"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value={editRoleGroupEmail}
                onChange={(e) => setEditRoleGroupEmail(e.target.value)}
              >
                <option value="">None</option>
                {workspaceGroups.map((g) => (
                  <option key={g.id} value={g.email}>
                    {g.name} ({g.email})
                  </option>
                ))}
              </select>
            </div>

            {/* Warning if group is being changed and there was a previous mapping */}
            {editingRole && (() => {
              const currentMapping = groupMappings[editingRole.application_id]?.find(
                (m) => m.role_id === editingRole.id
              );
              const currentGroup = currentMapping?.google_group_email || "";
              if (currentGroup && editRoleGroupEmail !== currentGroup) {
                return (
                  <div className="text-sm text-amber-700 bg-amber-50 border border-amber-200 p-3 rounded-md">
                    Changing or removing the group will revoke access for all users currently assigned this role through the previous group.
                  </div>
                );
              }
              return null;
            })()}

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={resetRoleEditModal}
              >
                Cancel
              </Button>
              <Button
                type="submit"
                disabled={editRoleSubmitting}
              >
                {editRoleSubmitting ? "Saving..." : "Save Changes"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </ProtectedLayout>
  );
}
