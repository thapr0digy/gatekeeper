export interface User {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  github_username?: string;
  department?: string;
  job_title?: string;
  manager_id?: string;
  is_active: boolean;
  is_admin: boolean;
  created_at: string;
  updated_at: string;
}

export type CriticalityLevel = "standard" | "sensitive" | "critical";

// Three-factor classification types
export type DataSensitivity =
  | "pii" | "phi" | "financial" | "credentials"
  | "source_code" | "internal_business" | "infrastructure"
  | "public" | "none";

export type ToolType = "internal" | "external";

export type BusinessCriticality = "mission_critical" | "important" | "nice_to_have";

export const TOOL_TYPE_OPTIONS = [
  { value: "internal" as const, label: "Internal (Hosted/controlled by our org)" },
  { value: "external" as const, label: "External (Third-party SaaS/services)" },
] as const;

export const DATA_SENSITIVITY_OPTIONS = [
  { value: "pii" as const, label: "PII (Personal Data)" },
  { value: "phi" as const, label: "PHI (Health Data)" },
  { value: "financial" as const, label: "Financial / Payment Data" },
  { value: "credentials" as const, label: "Credentials / Secrets" },
  { value: "source_code" as const, label: "Source Code / IP" },
  { value: "internal_business" as const, label: "Internal Business Data" },
  { value: "infrastructure" as const, label: "Infrastructure Config" },
  { value: "public" as const, label: "Public Data" },
  { value: "none" as const, label: "No Sensitive Data" },
] as const;

export const BUSINESS_CRITICALITY_OPTIONS = [
  { value: "mission_critical" as const, label: "Mission Critical", description: "Operations depend on it" },
  { value: "important" as const, label: "Important", description: "Moderate business impact" },
  { value: "nice_to_have" as const, label: "Nice to Have", description: "Low impact if unavailable" },
] as const;

// Client-side three-factor calculation for real-time preview
export function calculateCriticality(
  dataSensitivity: DataSensitivity,
  toolType: ToolType,
  businessCriticality: BusinessCriticality
): { level: "critical" | "sensitive" | "standard"; duration: string } {

  // Step 1: Determine base criticality
  let baseCriticality: "critical" | "sensitive" | "standard" = "standard";

  // Critical data types
  if (["pii", "phi", "financial", "credentials"].includes(dataSensitivity)) {
    baseCriticality = "critical";
  }
  // Sensitive data exposed externally becomes critical
  else if (toolType === "external" &&
           ["source_code", "internal_business", "infrastructure"].includes(dataSensitivity)) {
    baseCriticality = "critical";
  }
  // Sensitive data internally, public data externally
  else if ((toolType === "internal" &&
            ["source_code", "internal_business", "infrastructure"].includes(dataSensitivity)) ||
           (toolType === "external" && dataSensitivity === "public")) {
    baseCriticality = "sensitive";
  }

  // Step 2: Apply business criticality modifier
  let finalCriticality = baseCriticality;
  if (businessCriticality === "mission_critical") {
    if (baseCriticality === "standard") finalCriticality = "sensitive";
    else if (baseCriticality === "sensitive") finalCriticality = "critical";
  }

  // Step 3: Calculate duration
  const duration = calculateDuration(finalCriticality, businessCriticality, dataSensitivity, toolType);

  return { level: finalCriticality, duration };
}

function calculateDuration(
  criticality: "critical" | "sensitive" | "standard",
  businessCriticality: BusinessCriticality,
  dataSensitivity: DataSensitivity,
  toolType: ToolType
): string {
  let baseDuration: number;

  // Base durations in hours
  if (criticality === "critical") {
    // External regulatory data gets 12h, others get 24h
    const isRegulatory = ["pii", "phi", "financial", "credentials"].includes(dataSensitivity);
    baseDuration = (toolType === "external" && isRegulatory) ? 12 : 24;
  } else if (criticality === "sensitive") {
    baseDuration = 7 * 24; // 7 days
  } else {
    baseDuration = 14 * 24; // 14 days
  }

  // Apply business criticality modifiers (whole units only)
  let finalDuration = baseDuration;
  if (businessCriticality === "mission_critical") {
    if (criticality === "sensitive") {
      finalDuration = 3 * 24; // 3 days instead of 1 week
    } else {
      finalDuration = baseDuration * 0.5; // -50% for Critical/Standard
    }
  } else if (businessCriticality === "nice_to_have") {
    if (criticality === "standard") {
      finalDuration = 3 * 7 * 24; // 3 weeks instead of 2 weeks
    } else if (criticality === "sensitive") {
      finalDuration = 10 * 24; // 10 days instead of 1 week
    } else {
      finalDuration = baseDuration * 1.5; // +50% for Critical
    }
  }

  // Format duration string (whole units only)
  if (finalDuration < 24) {
    return `${finalDuration}h`;
  } else if (finalDuration < 7 * 24) {
    return `${finalDuration / 24}d`;
  } else {
    const weeks = finalDuration / (7 * 24);
    return weeks === 1 ? "1wk" : `${weeks}wk`;
  }
}

export interface ExpirationOption {
  hours: number;
  label: string;
  is_default?: boolean;
}

export interface Application {
  id: string;
  name: string;
  description?: string;
  app_type: "github" | "custom" | "google_workspace";
  external_id?: string;

  // Multiple owners replace single owner
  owner_ids: string[];
  owners?: User[];

  requires_approval: boolean;
  is_active: boolean;

  // Three-factor classification fields (keep existing)
  data_sensitivity: DataSensitivity;
  tool_type: ToolType;
  business_criticality: BusinessCriticality;
  criticality_level: CriticalityLevel;
  max_access_duration_hours: number;
  default_access_duration_hours: number;
  expiration_options?: ExpirationOption[];
  created_at: string;
  updated_at: string;

  // Remove deprecated fields
  // owner_id?: string;
  // owner?: User;
}

export interface Role {
  id: string;
  application_id: string;
  name: string;
  description?: string;
  permission?: string;
  permissions?: Record<string, unknown>;
  is_active: boolean;
  created_at: string;
  updated_at: string;
  application?: Application;
}

export type ApprovalStatus = "pending" | "approved" | "rejected";

export interface AccessRequest {
  id: string;
  requester_id: string;
  role_id: string;
  status: "pending" | "approved" | "rejected" | "revoked" | "expired";
  justification: string;
  requested_at: string;
  expires_at?: string;

  // Manager approval
  manager_status: ApprovalStatus;
  manager_reviewed_by?: string;
  manager_reviewed_at?: string;
  manager_notes?: string;
  manager_reviewer?: User;

  // Owner approval
  owner_status: ApprovalStatus;
  owner_reviewed_by?: string;
  owner_reviewed_at?: string;
  owner_notes?: string;
  owner_reviewer?: User;

  // Rejection message
  rejection_message?: string;

  // Legacy fields
  reviewed_by?: string;
  reviewed_at?: string;
  review_notes?: string;

  created_at: string;
  updated_at: string;
  requester?: User;
  role?: Role;
  reviewer?: User;
}

export interface AuditLog {
  id: string;
  user_id?: string;
  action: string;
  resource_type: string;
  resource_id?: string;
  metadata?: Record<string, unknown>;
  ip_address?: string;
  user_agent?: string;
  created_at: string;
  user?: User;
}

export interface AuditLogFilters {
  action?: string;
  resource_type?: string;
  start_date?: string;
  end_date?: string;
  user_id?: string;
}

export interface ApiResponseMeta {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
}

export interface ApiResponse<T> {
  data?: T;
  error?: string;
  message?: string;
  meta?: ApiResponseMeta;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  per_page: number;
}

// Google Workspace Integration Types

export interface WorkspaceGroup {
  id: string;
  google_group_id: string;
  email: string;
  name: string;
  description?: string;
  direct_members_count: number;
  group_type: string;
  is_active: boolean;
  last_synced_at?: string;
  created_at: string;
  updated_at: string;
  members?: WorkspaceGroupMember[];
}

export interface WorkspaceGroupMember {
  id: string;
  group_id: string;
  user_id: string;
  member_type: "MEMBER" | "MANAGER" | "OWNER";
  joined_at: string;
  synced_at: string;
  user?: User;
  group?: WorkspaceGroup;
}

export interface WorkspaceOrgUnit {
  id: string;
  google_org_unit_id: string;
  name: string;
  org_unit_path: string;
  parent_org_unit_id?: string;
  is_active: boolean;
  last_synced_at?: string;
  created_at: string;
  updated_at: string;
  parent_org_unit?: WorkspaceOrgUnit;
  child_org_units?: WorkspaceOrgUnit[];
  users?: User[];
}

export type WorkspaceSyncType = "full_sync" | "users_only" | "groups_only" | "org_units_only" | "delta_sync";
export type WorkspaceSyncStatus = "pending" | "running" | "completed" | "failed" | "cancelled";

export interface WorkspaceSyncStatusItem {
  id: string;
  sync_type: WorkspaceSyncType;
  status: WorkspaceSyncStatus;
  started_at: string;
  completed_at?: string;
  last_activity: string;
  error_message?: string;
  total_records: number;
  processed_records: number;
  failed_records: number;
  trigger_user?: string;
  sync_details?: string;
  created_at: string;
  updated_at: string;
  trigger?: User;
}

export interface PaginationMeta {
  current_page: number;
  per_page: number;
  total_count: number;
  total_pages: number;
  has_next: boolean;
  has_prev: boolean;
}

export interface WorkspaceSyncResponse {
  active_syncs: WorkspaceSyncStatusItem[];
  recent_history: WorkspaceSyncStatusItem[];
  history_count: number;
  pagination: PaginationMeta;
  latest_full_sync?: WorkspaceSyncStatusItem;
  latest_group_sync?: WorkspaceSyncStatusItem;
}

// Sync detail types

export interface SyncChange {
  action: string;
  resource: string;
  group?: string;
  name?: string;
  detail?: string;
}

export interface WorkspaceSyncDetail extends WorkspaceSyncStatusItem {
  parsed_changes?: SyncChange[];
  parsed_errors?: string[];
}

export interface TerraformSyncOperationDetail extends TerraformSyncOperation {
  metadata?: Record<string, unknown>;
}

export interface ApplicationGroupMapping {
  id: string;
  application_id: string;
  role_id: string;
  google_group_email: string;
  created_at: string;
  updated_at: string;
}

export interface WorkspaceGroupFilter {
  email?: string;
  group_type?: string;
  is_active?: boolean;
}

export interface WorkspaceOrgUnitFilter {
  parent_id?: string;
  path_prefix?: string;
  is_active?: boolean;
}

// Integration sync types
export interface IntegrationProvider {
  provider: string;
  label: string;
  status: "in_sync" | "drift" | "error" | "no_data";
  resource_count: number;
  last_sync_at?: string;
}

export interface IntegrationStatusResponse {
  integrations: IntegrationProvider[];
  last_operation?: {
    id: string;
    status: string;
    started_at: string;
    triggered_by: string;
  };
  worker_running: boolean;
}

export interface TerraformSyncOperation {
  id: string;
  operation_type: string;
  provider: string;
  status: string;
  started_at: string;
  completed_at?: string;
  duration?: string;
  resources_created: number;
  resources_updated: number;
  resources_deleted: number;
  roles_created: number;
  roles_updated: number;
  error_message?: string;
  triggered_by: string;
}

// Revocation monitoring types
export interface RevocationSummary {
  total_queued: number;
  total_completed: number;
  total_failed: number;
  total_skipped: number;
  total_resolved: number;
  failed_last_24h: number;
  completed_last_24h: number;
  nats_connected: boolean;
}

export interface RevocationEventEntry {
  id: string;
  action: string;
  user_email?: string;
  application_id?: string;
  application_name?: string;
  role_id?: string;
  google_group_email?: string;
  error?: string;
  reason?: string;
  attempts?: number;
  created_at: string;
}

// Drift detection types
export type DriftType = "unauthorized_access" | "missing_access";
export type DriftRemediationStatus = "pending" | "removed" | "approved" | "ignored";

export interface DriftEvent {
  id: string;
  provider: string;
  drift_type: DriftType;
  external_user: string;
  external_resource: string;
  google_group_email?: string;
  role_id?: string;
  application_id?: string;
  detected_at: string;
  remediation_status: DriftRemediationStatus;
  remediation_action?: string;
  remediated_at?: string;
  remediated_by?: string;
  notes?: string;
  created_at: string;
  updated_at: string;
  role?: Role;
  application?: Application;
}

export interface DriftSummary {
  total_pending: number;
  total_removed: number;
  total_approved: number;
  total_ignored: number;
  pending_last_24h: number;
  last_scan_at?: string;
}

export interface DriftScanResult {
  mappings_scanned: number;
  drift_events_created: number;
  errors: number;
  duration: number;
  error?: string;
}
