import {
  User,
  Application,
  Role,
  AccessRequest,
  AuditLog,
  AuditLogFilters,
  ApiResponse,
  ApiResponseMeta,
  PaginatedResponse,
  ApplicationGroupMapping,
  WorkspaceGroup,
  WorkspaceGroupMember,
  WorkspaceOrgUnit,
  WorkspaceSyncResponse,
  WorkspaceSyncStatusItem,
  WorkspaceSyncType,
  IntegrationStatusResponse,
  TerraformSyncOperation,
  TerraformSyncOperationDetail,
  WorkspaceSyncDetail,
  DriftEvent,
  DriftScanResult,
  DriftSummary,
  RevocationSummary,
  RevocationEventEntry,
} from "./types";

const API_BASE = "/api";

async function fetchApi<T>(
  endpoint: string,
  options?: RequestInit
): Promise<ApiResponse<T>> {
  const headers: HeadersInit = {
    "Content-Type": "application/json",
    ...options?.headers,
  };

  try {
    const response = await fetch(`${API_BASE}${endpoint}`, {
      ...options,
      headers,
      credentials: "include",
    });

    if (response.status === 401) {
      // Attempt to refresh the token
      const refreshResp = await fetch(`${API_BASE}/v1/auth/refresh`, {
        method: "POST",
        credentials: "include",
      });
      if (refreshResp.ok) {
        // Retry the original request
        const retryResponse = await fetch(`${API_BASE}${endpoint}`, {
          ...options,
          headers,
          credentials: "include",
        });
        if (retryResponse.ok) {
          const retryData = await retryResponse.json();
          const retryResult: ApiResponse<T> = { data: retryData.data ?? retryData };
          if (retryData.meta) {
            retryResult.meta = retryData.meta as ApiResponseMeta;
          }
          return retryResult;
        }
      }
      if (typeof window !== "undefined" && window.location.pathname !== "/login") {
        window.location.href = "/login";
      }
      return { error: "Unauthorized" };
    }

    const body = await response.json();

    if (!response.ok) {
      const msg = body.error?.message || body.error || "An error occurred";
      return { error: msg };
    }

    // Unwrap the standard API envelope { success, data, meta }
    const result: ApiResponse<T> = { data: body.data ?? body };
    if (body.meta) {
      result.meta = body.meta as ApiResponseMeta;
    }
    return result;
  } catch (error) {
    return { error: error instanceof Error ? error.message : "Network error" };
  }
}

// Auth
export async function getCurrentUser(): Promise<ApiResponse<User>> {
  return fetchApi<User>("/v1/users/me");
}

export async function logout(): Promise<void> {
  await fetch(`${API_BASE}/v1/auth/logout`, {
    method: "POST",
    credentials: "include",
  });
  window.location.href = "/login";
}

// Current user's roles
export async function getMyRoles(): Promise<ApiResponse<Role[]>> {
  return fetchApi<Role[]>("/v1/users/me/roles");
}

// Users
export async function getUsers(
  page = 1,
  perPage = 20
): Promise<ApiResponse<PaginatedResponse<User>>> {
  return fetchApi<PaginatedResponse<User>>(
    `/v1/users?page=${page}&per_page=${perPage}`
  );
}

export async function getUser(id: string): Promise<ApiResponse<User>> {
  return fetchApi<User>(`/v1/users/${id}`);
}

export async function getDirectReports(userId: string): Promise<ApiResponse<User[]>> {
  return fetchApi<User[]>(`/v1/users/${userId}/direct-reports`);
}

export async function getUserRoles(userId: string): Promise<ApiResponse<Role[]>> {
  return fetchApi<Role[]>(`/v1/users/${userId}/roles`);
}

export async function updateUser(
  id: string,
  data: Partial<User>
): Promise<ApiResponse<User>> {
  return fetchApi<User>(`/v1/users/${id}`, {
    method: "PATCH",
    body: JSON.stringify(data),
  });
}

// Applications
export async function getApplications(): Promise<ApiResponse<Application[]>> {
  return fetchApi<Application[]>("/v1/applications");
}

export async function getApplication(
  id: string
): Promise<ApiResponse<Application>> {
  return fetchApi<Application>(`/v1/applications/${id}`);
}

export async function createApplication(
  data: Partial<Application>
): Promise<ApiResponse<Application>> {
  return fetchApi<Application>("/v1/applications", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export async function updateApplication(
  id: string,
  data: Partial<Application>
): Promise<ApiResponse<Application>> {
  return fetchApi<Application>(`/v1/applications/${id}`, {
    method: "PATCH",
    body: JSON.stringify(data),
  });
}

export async function deleteApplication(
  id: string
): Promise<ApiResponse<{ message: string; deleted_application: string }>> {
  return fetchApi<{ message: string; deleted_application: string }>(`/v1/applications/${id}`, {
    method: "DELETE",
  });
}

export async function createRole(data: {
  application_id: string;
  name: string;
  description?: string;
  permission?: string;
  google_group_email?: string;
}): Promise<ApiResponse<Role>> {
  return fetchApi<Role>("/v1/roles", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

// Roles
export async function getRoles(
  applicationId?: string
): Promise<ApiResponse<Role[]>> {
  const query = applicationId ? `?application_id=${applicationId}` : "";
  return fetchApi<Role[]>(`/v1/roles${query}`);
}

export async function getRole(id: string): Promise<ApiResponse<Role>> {
  return fetchApi<Role>(`/v1/roles/${id}`);
}

export async function updateRole(
  id: string,
  data: { name?: string; description?: string; permission?: string; is_active?: boolean; google_group_email?: string }
): Promise<ApiResponse<Role>> {
  return fetchApi<Role>(`/v1/roles/${id}`, {
    method: "PATCH",
    body: JSON.stringify(data),
  });
}

export async function getApplicationGroupMappings(
  appId: string
): Promise<ApiResponse<ApplicationGroupMapping[]>> {
  const resp = await fetchApi<{ mappings: ApplicationGroupMapping[] }>(`/v1/applications/${appId}/group-mappings`);
  if (resp.error) return { error: resp.error };
  return { data: resp.data?.mappings ?? [] };
}

// Access Requests
export async function getAccessRequests(
  status?: string
): Promise<ApiResponse<AccessRequest[]>> {
  const query = status ? `?status=${status}` : "";
  return fetchApi<AccessRequest[]>(`/v1/access-requests${query}`);
}

export async function getMyAccessRequests(): Promise<
  ApiResponse<AccessRequest[]>
> {
  return fetchApi<AccessRequest[]>("/v1/access-requests/me");
}

export async function getPendingApprovals(): Promise<
  ApiResponse<AccessRequest[]>
> {
  return fetchApi<AccessRequest[]>("/v1/access-requests/pending-approvals");
}

export async function createAccessRequest(data: {
  role_id: string;
  justification: string;
  expires_at?: string;
}): Promise<ApiResponse<AccessRequest>> {
  return fetchApi<AccessRequest>("/v1/access-requests", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export async function cancelAccessRequest(id: string): Promise<ApiResponse<void>> {
  return fetchApi<void>(`/v1/access-requests/${id}`, {
    method: "DELETE",
  });
}

export async function approveAccessRequest(
  id: string,
  notes?: string
): Promise<ApiResponse<AccessRequest>> {
  return fetchApi<AccessRequest>(`/v1/access-requests/${id}/review`, {
    method: "POST",
    body: JSON.stringify({ action: "approve", notes }),
  });
}

export async function denyAccessRequest(
  id: string,
  rejectionMessage: string,
  notes?: string
): Promise<ApiResponse<AccessRequest>> {
  return fetchApi<AccessRequest>(`/v1/access-requests/${id}/review`, {
    method: "POST",
    body: JSON.stringify({
      action: "reject",
      rejection_message: rejectionMessage,
      notes
    }),
  });
}

export async function revokeAccessRequest(
  id: string
): Promise<ApiResponse<AccessRequest>> {
  return fetchApi<AccessRequest>(`/v1/access-requests/${id}/revoke`, {
    method: "POST",
  });
}

// Admin: Group Scripts
export interface GroupScriptsData {
  domain: string;
  groups: Array<{
    email: string;
    display_name: string;
    description: string;
    app_name: string;
    role_name: string;
  }>;
  scripts: {
    create: string;
    verify: string;
    rollback: string;
  };
}

export async function getGroupScripts(): Promise<ApiResponse<GroupScriptsData>> {
  return fetchApi<GroupScriptsData>("/v1/admin/group-scripts");
}

// Audit Logs

function buildAuditLogParams(filters?: AuditLogFilters): URLSearchParams {
  const params = new URLSearchParams();
  if (filters?.action) params.set("action", filters.action);
  if (filters?.resource_type) params.set("resource_type", filters.resource_type);
  if (filters?.start_date) params.set("start_date", filters.start_date);
  if (filters?.end_date) params.set("end_date", filters.end_date);
  if (filters?.user_id) params.set("user_id", filters.user_id);
  return params;
}

export async function getAuditLogs(
  page = 1,
  perPage = 50,
  filters?: AuditLogFilters
): Promise<ApiResponse<PaginatedResponse<AuditLog>>> {
  const params = buildAuditLogParams(filters);
  params.set("page", String(page));
  params.set("per_page", String(perPage));
  const url = `/api/v1/audit-logs?${params.toString()}`;

  try {
    const response = await fetch(url, { credentials: "include" });

    if (response.status === 401) {
      const refreshResp = await fetch("/api/v1/auth/refresh", {
        method: "POST",
        credentials: "include",
      });
      if (refreshResp.ok) {
        const retryResponse = await fetch(url, { credentials: "include" });
        if (retryResponse.ok) {
          const body = await retryResponse.json();
          return {
            data: {
              data: body.data || [],
              total: body.meta?.total || 0,
              page: body.meta?.page || page,
              per_page: body.meta?.per_page || perPage,
            },
          };
        }
      }
      return { error: "Unauthorized" };
    }

    const body = await response.json();
    if (!response.ok) {
      return { error: body.error?.message || "An error occurred" };
    }

    return {
      data: {
        data: body.data || [],
        total: body.meta?.total || 0,
        page: body.meta?.page || page,
        per_page: body.meta?.per_page || perPage,
      },
    };
  } catch (error) {
    return { error: error instanceof Error ? error.message : "Network error" };
  }
}

export async function exportAuditLogs(
  filters?: AuditLogFilters
): Promise<Blob | null> {
  const params = buildAuditLogParams(filters);
  const url = `/api/v1/audit-logs/export?${params.toString()}`;

  try {
    const response = await fetch(url, { credentials: "include" });

    if (response.status === 401) {
      const refreshResp = await fetch("/api/v1/auth/refresh", {
        method: "POST",
        credentials: "include",
      });
      if (refreshResp.ok) {
        const retryResponse = await fetch(url, { credentials: "include" });
        if (retryResponse.ok) return retryResponse.blob();
      }
      return null;
    }

    if (!response.ok) return null;
    return response.blob();
  } catch {
    return null;
  }
}

// Workspace: Groups
// Backend returns { data: { groups: [...], pagination: {...} } }
export async function getWorkspaceGroups(): Promise<ApiResponse<WorkspaceGroup[]>> {
  const resp = await fetchApi<{ groups: WorkspaceGroup[] }>("/v1/workspace/groups");
  if (resp.error) return { error: resp.error };
  return { data: resp.data?.groups ?? [] };
}

export async function getWorkspaceGroup(id: string): Promise<ApiResponse<WorkspaceGroup>> {
  return fetchApi<WorkspaceGroup>(`/v1/workspace/groups/${id}`);
}

// Backend returns { data: { members: [...], count: N } }
export async function getGroupMembers(groupId: string): Promise<ApiResponse<WorkspaceGroupMember[]>> {
  const resp = await fetchApi<{ members: WorkspaceGroupMember[] }>(`/v1/workspace/groups/${groupId}/members`);
  if (resp.error) return { error: resp.error };
  return { data: resp.data?.members ?? [] };
}

// Workspace: Org Units
// Backend returns { data: { org_units: [...], pagination: {...} } }
export async function getWorkspaceOrgUnits(): Promise<ApiResponse<WorkspaceOrgUnit[]>> {
  const resp = await fetchApi<{ org_units: WorkspaceOrgUnit[] }>("/v1/workspace/org-units");
  if (resp.error) return { error: resp.error };
  return { data: resp.data?.org_units ?? [] };
}

export async function getWorkspaceOrgUnit(id: string): Promise<ApiResponse<WorkspaceOrgUnit>> {
  return fetchApi<WorkspaceOrgUnit>(`/v1/workspace/org-units/${id}`);
}

// Workspace: Sync
// Backend returns { data: { active_syncs, recent_history, history_count, ... } } — matches WorkspaceSyncResponse
export async function getWorkspaceSyncStatus(page = 1): Promise<ApiResponse<WorkspaceSyncResponse>> {
  return fetchApi<WorkspaceSyncResponse>(`/v1/workspace/sync/status?page=${page}&per_page=10`);
}

export async function triggerWorkspaceSync(syncType: WorkspaceSyncType): Promise<ApiResponse<WorkspaceSyncStatusItem>> {
  return fetchApi<WorkspaceSyncStatusItem>("/v1/workspace/sync", {
    method: "POST",
    body: JSON.stringify({ sync_type: syncType }),
  });
}

// Workspace: User groups
// Backend returns { data: { groups: [...], count: N } }
export async function getUserGroups(userId: string): Promise<ApiResponse<WorkspaceGroup[]>> {
  const resp = await fetchApi<{ groups: WorkspaceGroup[] }>(`/v1/users/${userId}/groups`);
  if (resp.error) return { error: resp.error };
  return { data: resp.data?.groups ?? [] };
}

// Integrations
export async function getIntegrationStatus(): Promise<ApiResponse<IntegrationStatusResponse>> {
  return fetchApi<IntegrationStatusResponse>("/v1/admin/integrations/status");
}

export async function triggerIntegrationSync(): Promise<ApiResponse<Record<string, unknown>>> {
  return fetchApi<Record<string, unknown>>("/v1/admin/integrations/sync", {
    method: "POST",
  });
}

export async function getIntegrationOperations(limit = 20): Promise<ApiResponse<{ operations: TerraformSyncOperation[]; count: number }>> {
  return fetchApi<{ operations: TerraformSyncOperation[]; count: number }>(
    `/v1/admin/integrations/operations?limit=${limit}`
  );
}

// Revocation monitoring
export async function getRevocationSummary(): Promise<ApiResponse<RevocationSummary>> {
  return fetchApi<RevocationSummary>("/v1/admin/revocations/summary");
}

export async function retryRevocationEvent(id: string): Promise<ApiResponse<Record<string, unknown>>> {
  return fetchApi<Record<string, unknown>>(`/v1/admin/revocations/events/${id}/retry`, {
    method: "POST",
  });
}

export async function resolveRevocationEvent(id: string): Promise<ApiResponse<Record<string, unknown>>> {
  return fetchApi<Record<string, unknown>>(`/v1/admin/revocations/events/${id}/resolve`, {
    method: "POST",
  });
}

// Sync detail endpoints
export async function getWorkspaceSyncDetail(id: string): Promise<ApiResponse<WorkspaceSyncDetail>> {
  return fetchApi<WorkspaceSyncDetail>(`/v1/workspace/sync/${id}`);
}

export async function getTerraformSyncOperation(id: string): Promise<ApiResponse<TerraformSyncOperationDetail>> {
  return fetchApi<TerraformSyncOperationDetail>(`/v1/admin/integrations/operations/${id}`);
}

export async function getRevocationEvents(params?: {
  status?: string;
  user_email?: string;
  start_date?: string;
  end_date?: string;
  page?: number;
  per_page?: number;
}): Promise<ApiResponse<RevocationEventEntry[]>> {
  const searchParams = new URLSearchParams();
  if (params?.status) searchParams.set("status", params.status);
  if (params?.user_email) searchParams.set("user_email", params.user_email);
  if (params?.start_date) searchParams.set("start_date", params.start_date);
  if (params?.end_date) searchParams.set("end_date", params.end_date);
  if (params?.page) searchParams.set("page", String(params.page));
  if (params?.per_page) searchParams.set("per_page", String(params.per_page));
  const qs = searchParams.toString();
  return fetchApi<RevocationEventEntry[]>(`/v1/admin/revocations/events${qs ? `?${qs}` : ""}`);
}

// Drift detection
export async function getDriftSummary(): Promise<ApiResponse<DriftSummary>> {
  return fetchApi<DriftSummary>("/v1/admin/drift/summary");
}

export async function getDriftEvents(params?: {
  status?: string;
  provider?: string;
  drift_type?: string;
  start_date?: string;
  end_date?: string;
  page?: number;
  per_page?: number;
}): Promise<ApiResponse<DriftEvent[]>> {
  const searchParams = new URLSearchParams();
  if (params?.status) searchParams.set("status", params.status);
  if (params?.provider) searchParams.set("provider", params.provider);
  if (params?.drift_type) searchParams.set("drift_type", params.drift_type);
  if (params?.start_date) searchParams.set("start_date", params.start_date);
  if (params?.end_date) searchParams.set("end_date", params.end_date);
  if (params?.page) searchParams.set("page", String(params.page));
  if (params?.per_page) searchParams.set("per_page", String(params.per_page));
  const qs = searchParams.toString();
  return fetchApi<DriftEvent[]>(`/v1/admin/drift/events${qs ? `?${qs}` : ""}`);
}

export async function remediateDriftEvent(
  id: string,
  action: string,
  notes?: string
): Promise<ApiResponse<DriftEvent>> {
  return fetchApi<DriftEvent>(`/v1/admin/drift/${id}/remediate`, {
    method: "POST",
    body: JSON.stringify({ action, notes: notes || "" }),
  });
}

export async function triggerDriftScan(): Promise<ApiResponse<DriftScanResult>> {
  return fetchApi<DriftScanResult>("/v1/admin/drift/scan", {
    method: "POST",
  });
}
