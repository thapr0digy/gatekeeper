# Integration Sync Redesign

## Date: 2026-02-28

## Problem

Gatekeeper's Settings > Integrations page shows hardcoded "Not Configured" statuses with no backend connection. GitHub integration config is env-var based with no runtime visibility. The sync infrastructure is split between workspace sync and terraform sync with no unified view.

## Design Decisions

1. **Terraform is the source of truth** for all integration configuration. No DB-stored integration configs.
2. **PR-based flow** for all integration changes — admin modifies Terraform, PR reviewed, merged, applied.
3. **CI webhook** delivers `terraform output -json` directly to Gatekeeper — no terraform binary needed at runtime.
4. **No Integrations config page** — replaced by a sync health dashboard that shows reconciliation status.
5. **Multiple GitHub orgs** supported via Terraform outputs (each org is a provider entry in `TerraformResource`).

## Architecture

```
Terraform CI Pipeline
    → terraform apply
    → terraform output -json
    → POST /api/v1/admin/integrations/sync/webhook  (outputs as payload)
        → Gatekeeper reconciles DB state (TerraformResource table)
            → Frontend: /admin/integrations/sync shows health
            → Dashboard widget shows brief overview
```

## Components

### 1. Backend: Webhook Endpoint

**Route:** `POST /api/v1/admin/integrations/sync/webhook`

- Accepts `terraform output -json` as request body
- Authenticated via `X-Webhook-Secret` header (env: `TERRAFORM_WEBHOOK_SECRET`)
- Calls `syncService.SyncFromOutputs(ctx, outputs)` — same reconciliation logic as existing `SyncFromTerraform`, skipping the shell-out to `terraform output -json`
- Returns sync operation result

### 2. Backend: Integration Status API

**Route:** `GET /api/v1/admin/integrations/status`

Returns per-provider health from existing `TerraformResource` and `TerraformSyncOperation` tables:

```json
{
  "integrations": [
    {
      "provider": "github",
      "label": "GitHub",
      "status": "in_sync",
      "resource_count": 3,
      "last_sync_at": "2026-02-28T...",
      "drift_count": 0
    }
  ],
  "last_operation": { ... },
  "worker_running": true
}
```

No new DB tables required.

### 3. Backend: Route Migration

| Old Route | New Route |
|-----------|-----------|
| `POST /admin/terraform/sync` | `POST /admin/integrations/sync` |
| `GET /admin/terraform/sync/status` | `GET /admin/integrations/sync/status` |
| `GET /admin/terraform/resources` | `GET /admin/integrations/resources` |
| `GET /admin/terraform/operations` | `GET /admin/integrations/operations` |
| `GET /admin/terraform/operations/{id}` | `GET /admin/integrations/operations/{id}` |
| *(new)* | `POST /admin/integrations/sync/webhook` |
| *(new)* | `GET /admin/integrations/status` |

### 4. Frontend: Sync Page Move & Expansion

**From:** `/admin/workspace/sync` → **To:** `/admin/integrations/sync`

- Integration Health section at top: per-provider status cards from `GET /admin/integrations/status`
- Unified sync history below: both workspace and terraform sync operations in a merged timeline
- Existing trigger controls (Full Sync, Groups Only, Org Units Only) remain for workspace sync
- Terraform sync trigger button added

### 5. Frontend: Dashboard Widget (Admin Only)

Card on admin dashboard linking to `/admin/integrations/sync`:

```
┌─────────────────────────────────────┐
│ Integration Sync            View → │
│ 2 integrations · All in sync       │
│ Last sync: 3 minutes ago           │
└─────────────────────────────────────┘
```

Shows drift count if any provider has drift.

### 6. Frontend: Settings Page Cleanup

- Remove all three integration cards (Google Workspace Sync, GitHub Integration, Rippling HRIS)
- Keep Authentication and Platform sections
- Update sidebar: "Sync Status" → "Integration Sync", href → `/admin/integrations/sync`

### 7. Code Removal

- Delete `frontend/src/app/admin/workspace/sync/` directory
- Remove `SyncStatusIndicator` component if unused after move
- Remove hardcoded integration status from settings page
- Clean up orphaned types/API functions

## Sync Service Changes

The key refactor is extracting output parsing from terraform execution:

```
SyncFromTerraform(ctx)           // existing: shells out, parses, reconciles
    ↓ refactor into
getTerraformOutputs(ctx)         // shells out to `terraform output -json`
    → SyncFromOutputs(ctx, map)  // NEW: accepts pre-parsed outputs, reconciles

Webhook handler calls SyncFromOutputs directly.
Scheduled worker still calls SyncFromTerraform (which calls SyncFromOutputs internally).
```

## Env Vars

```bash
# New
TERRAFORM_WEBHOOK_SECRET=<shared-secret>  # Required for webhook auth

# Existing (unchanged)
TERRAFORM_DIR=./terraform
TERRAFORM_SYNC_INTERVAL=5m
TERRAFORM_AUTO_CREATE_APPS=true
TERRAFORM_SYNC_DRY_RUN=false
```
