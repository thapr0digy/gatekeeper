# Plan: Sync Terraform-Defined Roles with Database — COMPLETED

> **Status:** Fully implemented. `SeedService.SeedDefaults()` runs on startup, seeding GitHub (8 teams), Gatekeeper, and Google Workspace apps/roles. All handlers, repositories, and access request validation are in place.

## Problem

Terraform defines 8 GitHub teams (roles) with repository permissions, but the database has no Application or Role records. The UI's applications list and access request forms have nothing to display.

## Current Architecture

- **Terraform → GitHub**: Terraform modules define teams, repo permissions, and accept `user_role_assignments` as input variables
- **DB → Terraform**: `TerraformService.GenerateGitHubTfvars()` reads DB roles and generates tfvars — the DB is already the source of truth for assignments
- **Missing link**: Nothing populates Application/Role records in the DB from what Terraform defines

## Approach: DB as Source of Truth with Startup Seed

Make the database the single source of truth. On server startup, seed the database with the known applications and roles derived from the Terraform configuration. This is a simple, deterministic approach — no Terraform state parsing or HCL reading needed.

### Why not parse Terraform files or state?
- HCL parsing adds complexity and a Go dependency
- `terraform show` requires Terraform installed and initialized
- The roles are well-known and change infrequently (team structure changes are deliberate)
- A seed definition in Go is easy to maintain alongside Terraform changes

## Implementation Steps

### 1. Create a seed service (`internal/services/seed_service.go`)

Define the known applications and roles in Go code, mirroring what Terraform manages:

```go
// Defines: "GitHub" application (type: github, external_id: "lindosecurity")
// With roles:
//   - data-and-automation-team (push)
//   - dev-interns-team (pull)
//   - dev-team (push)
//   - infra-team (maintain)
//   - product-team (pull)
//   - qa-team (push)
//   - security-team (admin)
//   - support-team (pull)
// Each role gets TerraformResource set (e.g. "github_team.dev-team")
```

The seed is **idempotent** — it uses `GetByName`/`GetByExternalID` to check existence before creating, and updates descriptions/permissions if they've changed. Runs on every server startup with no harm.

### 2. Wire seed into `cmd/server/main.go`

Call `seedService.SeedDefaults(ctx)` after DB migration, before starting the HTTP server. Log what was created vs already existed.

### 3. Implement application and role handlers

Create `internal/handlers/applications.go` and `internal/handlers/roles.go` with the existing repository interfaces:

- `GET /api/v1/applications` — list all active applications (with roles preloaded)
- `GET /api/v1/applications/{id}` — get application detail
- `GET /api/v1/roles` — list roles, optionally filtered by `?application_id=`
- `GET /api/v1/roles/{id}` — get role detail

Replace the `notImplemented` stubs in `main.go`.

### 4. Update access request creation to validate role belongs to an active application

In `AccessRequestHandler.Create`, after verifying the role exists, also check `role.IsActive` and that the parent application is active.

## Files to Create/Modify

| File | Action |
|------|--------|
| `internal/services/seed_service.go` | **Create** — idempotent seed logic |
| `internal/handlers/applications.go` | **Create** — application list/detail endpoints |
| `internal/handlers/roles.go` | **Create** — role list/detail endpoints |
| `cmd/server/main.go` | **Modify** — wire seed service, wire new handlers, replace stubs |
| `internal/handlers/access_requests.go` | **Modify** — add active check on role/application |

## Verification

1. Start the server → check logs for seed output
2. `curl http://localhost:8080/api/v1/applications` → returns GitHub app with 8 roles
3. `curl http://localhost:8080/api/v1/roles` → returns all 8 roles
4. Restart server → seed runs again with no duplicates
5. Frontend applications page displays the seeded data
6. Access request form can select roles from the seeded list
