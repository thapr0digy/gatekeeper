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
  TOOL_TYPE_OPTIONS,
  DATA_SENSITIVITY_OPTIONS,
  BUSINESS_CRITICALITY_OPTIONS,
  calculateCriticality
} from "@/lib/types";

const appTypeLabels: Record<Application["app_type"], string> = {
  github: "GitHub",
  okta: "Okta",
  custom: "Custom",
  google_workspace: "Google Workspace",
};

interface RoleEntry {
  name: string;
  description: string;
}

const emptyRole = (): RoleEntry => ({
  name: "",
  description: "",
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

  const fetchApplications = useCallback(async () => {
    const response = await getApplications();
    if (response.data) {
      setApplications(response.data);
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
    const response = await getRoles(appId);
    if (response.data) {
      setRoles((prev) => ({ ...prev, [appId]: response.data! }));
    }
    setExpandedApp(appId);
  };

  const openModal = async () => {
    setShowModal(true);
    if (allUsers.length === 0) {
      const resp = await getUsers(1, 100);
      if (resp.data) {
        setAllUsers(resp.data.data);
      }
    }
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

  const updateRole = (index: number, field: keyof RoleEntry, value: string) => {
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

  const openEditModal = async (app: Application, e: React.MouseEvent) => {
    e.stopPropagation();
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

  const openDeleteModal = (app: Application, e: React.MouseEvent) => {
    e.stopPropagation();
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

  const criticalityLabels: Record<CriticalityLevel, { label: string; color: string }> = {
    critical: { label: "Critical", color: "bg-red-100 text-red-800" },
    sensitive: { label: "Sensitive", color: "bg-orange-100 text-orange-800" },
    standard: { label: "Standard", color: "bg-green-100 text-green-800" },
  };


  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">Applications</h1>
            <p className="text-gray-600">
              Browse available applications and their roles
            </p>
          </div>
          {user?.is_admin && (
            <button onClick={openModal} className="btn-primary">
              Add
            </button>
          )}
        </div>

        <div className="card">
          {loading ? (
            <div className="text-center py-8">
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            </div>
          ) : applications.length === 0 ? (
            <div className="text-center py-8 text-gray-500">
              No applications configured
            </div>
          ) : (
            <div className="space-y-4">
              {applications.map((app) => (
                <div
                  key={app.id}
                  className="border border-gray-200 rounded-lg overflow-hidden"
                >
                  <div className="px-4 py-3 flex items-center justify-between hover:bg-gray-50 transition-colors">
                    <button
                      onClick={() => loadRoles(app.id)}
                      className="flex items-center gap-3 flex-1 text-left"
                    >
                      <div className="w-10 h-10 rounded-lg bg-blue-100 flex items-center justify-center text-blue-600 font-bold">
                        {app.name.charAt(0).toUpperCase()}
                      </div>
                      <div>
                        <div className="flex items-center gap-2">
                          <h3 className="font-medium text-gray-900">
                            {app.name}
                          </h3>
                          {app.criticality_level && (
                            <span className={`text-xs px-2 py-0.5 rounded-full ${criticalityLabels[app.criticality_level]?.color || criticalityLabels.standard.color}`}>
                              {criticalityLabels[app.criticality_level]?.label || "Standard"}
                            </span>
                          )}
                          {!app.is_active && (
                            <span className="text-xs px-2 py-0.5 rounded-full bg-gray-100 text-gray-600">
                              Inactive
                            </span>
                          )}
                        </div>
                        <p className="text-sm text-gray-500">
                          {appTypeLabels[app.app_type]}
                          {app.description && ` • ${app.description}`}
                        </p>
                      </div>
                    </button>
                    <div className="flex items-center gap-2">
                      {user?.is_admin && (
                        <>
                          <button
                            onClick={(e) => openEditModal(app, e)}
                            className="p-2 text-gray-400 hover:text-blue-600 hover:bg-blue-50 rounded-md transition-colors"
                            title="Edit application"
                          >
                            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                            </svg>
                          </button>
                          <button
                            onClick={(e) => openDeleteModal(app, e)}
                            className="p-2 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded-md transition-colors"
                            title="Delete application"
                          >
                            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                            </svg>
                          </button>
                        </>
                      )}
                      <button onClick={() => loadRoles(app.id)} className="p-2">
                        <svg
                          className={`w-5 h-5 text-gray-400 transition-transform ${
                            expandedApp === app.id ? "rotate-180" : ""
                          }`}
                          fill="none"
                          stroke="currentColor"
                          viewBox="0 0 24 24"
                        >
                          <path
                            strokeLinecap="round"
                            strokeLinejoin="round"
                            strokeWidth={2}
                            d="M19 9l-7 7-7-7"
                          />
                        </svg>
                      </button>
                    </div>
                  </div>

                  {expandedApp === app.id && (
                    <div className="border-t border-gray-200 bg-gray-50 p-4">
                      {roles[app.id]?.length === 0 ? (
                        <p className="text-sm text-gray-500">
                          No roles available
                        </p>
                      ) : (
                        <div className="space-y-2">
                          {roles[app.id]?.map((role) => (
                            <div
                              key={role.id}
                              className="flex items-center justify-between p-3 bg-white rounded-md"
                            >
                              <div>
                                <p className="font-medium text-gray-900">
                                  {role.name}
                                </p>
                                {role.description && (
                                  <p className="text-sm text-gray-500">
                                    {role.description}
                                  </p>
                                )}
                              </div>
                              <Link
                                href={`/requests/new?app=${app.id}&role=${role.id}`}
                                className="btn-primary text-sm"
                              >
                                Request
                              </Link>
                            </div>
                          ))}
                        </div>
                      )}
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Edit Application Modal */}
      {showEditModal && editingApp && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white rounded-lg shadow-xl w-full max-w-lg p-6 max-h-[90vh] overflow-y-auto">
            <h2 className="text-lg font-bold text-gray-900 mb-4">
              Edit Application
            </h2>
            <form onSubmit={handleEditSubmit} className="space-y-4">
              {editError && (
                <div className="text-sm text-red-600 bg-red-50 p-3 rounded">
                  {editError}
                </div>
              )}

              {/* Name */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Name <span className="text-red-500">*</span>
                </label>
                <input
                  type="text"
                  required
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  value={editName}
                  onChange={(e) => setEditName(e.target.value)}
                />
              </div>

              {/* Description */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Description
                </label>
                <textarea
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  rows={2}
                  value={editDescription}
                  onChange={(e) => setEditDescription(e.target.value)}
                />
              </div>

              {/* Tool Type */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Tool Type
                </label>
                <select
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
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
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Data Sensitivity
                  <span className="text-xs text-gray-500 font-normal ml-1">(select all that apply)</span>
                </label>
                <select
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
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
                          className="inline-flex items-center gap-1 bg-blue-100 text-blue-800 text-xs px-2 py-1 rounded-full"
                        >
                          {option?.label}
                          <button
                            type="button"
                            onClick={() => toggleEditDataSensitivity(sensitivity)}
                            className="hover:text-blue-600"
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
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Business Impact
                </label>
                <select
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  value={editBusinessCriticality}
                  onChange={(e) => setEditBusinessCriticality(e.target.value as BusinessCriticality)}
                >
                  {BUSINESS_CRITICALITY_OPTIONS.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
                <p className="text-xs text-gray-500 mt-1">
                  {BUSINESS_CRITICALITY_OPTIONS.find(opt => opt.value === editBusinessCriticality)?.description}
                </p>
              </div>

              {/* Real-time Criticality Preview */}
              <div className="p-4 bg-blue-50 border border-blue-200 rounded-md">
                <div className="flex items-center justify-between">
                  <span className="text-sm font-medium text-blue-900">
                    Derived Criticality:
                  </span>
                  <span className={`text-xs px-2 py-1 rounded-full font-medium ${
                    calculateCriticality(editDataSensitivity[0] || "none", editToolType, editBusinessCriticality).level === "critical"
                      ? "bg-red-100 text-red-800"
                      : calculateCriticality(editDataSensitivity[0] || "none", editToolType, editBusinessCriticality).level === "sensitive"
                      ? "bg-orange-100 text-orange-800"
                      : "bg-green-100 text-green-800"
                  }`}>
                    {calculateCriticality(editDataSensitivity[0] || "none", editToolType, editBusinessCriticality).level.charAt(0).toUpperCase() +
                     calculateCriticality(editDataSensitivity[0] || "none", editToolType, editBusinessCriticality).level.slice(1)}
                  </span>
                </div>
              </div>

              {/* System Owner(s) */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  System Owner(s)
                  <span className="text-xs text-gray-500 font-normal ml-1">(select all that apply)</span>
                </label>
                {allUsers.length === 0 ? (
                  <p className="text-sm text-gray-400">Loading users...</p>
                ) : (
                  <>
                    <select
                      className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                      value=""
                      onChange={(e) => {
                        if (e.target.value) toggleEditOwner(e.target.value);
                      }}
                    >
                      <option value="">Select a user...</option>
                      {allUsers
                        .filter((u) => !editOwnerIds.includes(u.id))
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
                              className="inline-flex items-center gap-1 bg-blue-100 text-blue-800 text-xs px-2 py-1 rounded-full"
                            >
                              {u?.first_name ? `${u.first_name} ${u.last_name}` : u?.email}
                              <button
                                type="button"
                                onClick={() => toggleEditOwner(id)}
                                className="hover:text-blue-600"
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
              <label className="flex items-center gap-2 text-sm text-gray-700">
                <input
                  type="checkbox"
                  checked={editRequiresApproval}
                  onChange={(e) => setEditRequiresApproval(e.target.checked)}
                  className="rounded border-gray-300"
                />
                Requires manager approval
              </label>

              {/* Is Active */}
              <label className="flex items-center gap-2 text-sm text-gray-700">
                <input
                  type="checkbox"
                  checked={editIsActive}
                  onChange={(e) => setEditIsActive(e.target.checked)}
                  className="rounded border-gray-300"
                />
                Active (users can request access)
              </label>

              {/* Actions */}
              <div className="flex justify-end gap-3 pt-2">
                <button
                  type="button"
                  onClick={resetEditModal}
                  className="px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 rounded-md"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={editSubmitting}
                  className="btn-primary text-sm disabled:opacity-50"
                >
                  {editSubmitting ? "Saving..." : "Save Changes"}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Delete Confirmation Modal */}
      {showDeleteModal && deletingApp && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white rounded-lg shadow-xl w-full max-w-md p-6">
            <h2 className="text-lg font-bold text-gray-900 mb-4">
              Delete Application
            </h2>
            <div className="space-y-4">
              {deleteError && (
                <div className="text-sm text-red-600 bg-red-50 p-3 rounded">
                  {deleteError}
                </div>
              )}

              <div className="text-sm text-gray-600">
                <p>Are you sure you want to delete this application?</p>
                <p className="font-medium text-gray-900 mt-2">
                  "{deletingApp.name}"
                </p>
                <p className="text-red-600 mt-2">
                  ⚠️ This action cannot be undone. All associated roles and access requests will also be deleted.
                </p>
              </div>

              {/* Actions */}
              <div className="flex justify-end gap-3 pt-2">
                <button
                  type="button"
                  onClick={resetDeleteModal}
                  disabled={deleteSubmitting}
                  className="px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 rounded-md disabled:opacity-50"
                >
                  Cancel
                </button>
                <button
                  onClick={handleDeleteSubmit}
                  disabled={deleteSubmitting}
                  className="px-4 py-2 text-sm bg-red-600 text-white hover:bg-red-700 rounded-md disabled:opacity-50"
                >
                  {deleteSubmitting ? "Deleting..." : "Delete Application"}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Add Application Modal */}
      {showModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white rounded-lg shadow-xl w-full max-w-2xl p-6 max-h-[90vh] overflow-y-auto">
            <h2 className="text-lg font-bold text-gray-900 mb-4">
              Add Application
            </h2>
            <form onSubmit={handleSubmit} className="space-y-5">
              {error && (
                <div className="text-sm text-red-600 bg-red-50 p-3 rounded">
                  {error}
                </div>
              )}

              {/* App Name */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Application Name <span className="text-red-500">*</span>
                </label>
                <input
                  type="text"
                  required
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  value={appName}
                  onChange={(e) => setAppName(e.target.value)}
                />
              </div>

              {/* Tool Type */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Tool Type <span className="text-red-500">*</span>
                </label>
                <select
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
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
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Data Sensitivity <span className="text-red-500">*</span>
                  <span className="text-xs text-gray-500 font-normal ml-1">(select all that apply)</span>
                </label>
                <select
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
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
                          className="inline-flex items-center gap-1 bg-blue-100 text-blue-800 text-xs px-2 py-1 rounded-full"
                        >
                          {option?.label}
                          <button
                            type="button"
                            onClick={() => toggleDataSensitivity(sensitivity)}
                            className="hover:text-blue-600"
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
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Business Impact <span className="text-red-500">*</span>
                </label>
                <select
                  className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  value={businessCriticality}
                  onChange={(e) => setBusinessCriticality(e.target.value as BusinessCriticality)}
                >
                  {BUSINESS_CRITICALITY_OPTIONS.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
                <p className="text-xs text-gray-500 mt-1">
                  {BUSINESS_CRITICALITY_OPTIONS.find(opt => opt.value === businessCriticality)?.description}
                </p>
              </div>

              {/* Real-time Criticality Preview */}
              <div className="p-4 bg-blue-50 border border-blue-200 rounded-md">
                <div className="flex items-center justify-between">
                  <span className="text-sm font-medium text-blue-900">
                    Derived Criticality:
                  </span>
                  <span className={`text-xs px-2 py-1 rounded-full font-medium ${
                    calculateCriticality(dataSensitivity[0] || "none", toolType, businessCriticality).level === "critical"
                      ? "bg-red-100 text-red-800"
                      : calculateCriticality(dataSensitivity[0] || "none", toolType, businessCriticality).level === "sensitive"
                      ? "bg-orange-100 text-orange-800"
                      : "bg-green-100 text-green-800"
                  }`}>
                    {calculateCriticality(dataSensitivity[0] || "none", toolType, businessCriticality).level.charAt(0).toUpperCase() +
                     calculateCriticality(dataSensitivity[0] || "none", toolType, businessCriticality).level.slice(1)}
                  </span>
                </div>
              </div>

              {/* System Owner(s) */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  System Owner(s)
                </label>
                {allUsers.length === 0 ? (
                  <p className="text-sm text-gray-400">Loading users...</p>
                ) : (
                  <>
                    <select
                      className="w-full border border-gray-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                      value=""
                      onChange={(e) => {
                        if (e.target.value) toggleOwner(e.target.value);
                      }}
                    >
                      <option value="">Select a user...</option>
                      {allUsers
                        .filter((u) => !ownerIds.includes(u.id))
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
                              className="inline-flex items-center gap-1 bg-blue-100 text-blue-800 text-xs px-2 py-1 rounded-full"
                            >
                              {u?.first_name ? `${u.first_name} ${u.last_name}` : id}
                              <button
                                type="button"
                                onClick={() => toggleOwner(id)}
                                className="hover:text-blue-600"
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
              <label className="flex items-center gap-2 text-sm text-gray-700">
                <input
                  type="checkbox"
                  checked={requiresApproval}
                  onChange={(e) => setRequiresApproval(e.target.checked)}
                  className="rounded border-gray-300"
                />
                Requires manager approval
              </label>

              {/* Roles */}
              <div>
                <div className="flex items-center justify-between mb-2">
                  <label className="block text-sm font-medium text-gray-700">
                    Roles <span className="text-red-500">*</span>
                  </label>
                  <button
                    type="button"
                    onClick={() =>
                      setRoleEntries((prev) => [...prev, emptyRole()])
                    }
                    className="text-sm text-blue-600 hover:text-blue-800"
                  >
                    + Add Role
                  </button>
                </div>
                <div className="space-y-3">
                  {roleEntries.map((role, i) => (
                    <div
                      key={i}
                      className="border border-gray-200 rounded-md p-3 space-y-2 bg-gray-50"
                    >
                      <div className="flex items-center justify-between">
                        <span className="text-xs font-medium text-gray-500">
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
                      <input
                        type="text"
                        placeholder="Role name *"
                        className="w-full border border-gray-300 rounded-md px-3 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                        value={role.name}
                        onChange={(e) => updateRole(i, "name", e.target.value)}
                      />
                      <input
                        type="text"
                        placeholder="Description (optional)"
                        className="w-full border border-gray-300 rounded-md px-3 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                        value={role.description}
                        onChange={(e) =>
                          updateRole(i, "description", e.target.value)
                        }
                      />
                    </div>
                  ))}
                </div>
              </div>

              {/* Actions */}
              <div className="flex justify-end gap-3 pt-2">
                <button
                  type="button"
                  onClick={resetModal}
                  className="px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 rounded-md"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={submitting}
                  className="btn-primary text-sm disabled:opacity-50"
                >
                  {submitting ? "Creating..." : "Create Application"}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </ProtectedLayout>
  );
}
