# Gatekeeper - Access Control Management Platform

## Project Overview

Gatekeeper is an access control management platform that integrates with Google Workspace and GitHub to provide centralized visibility and control over employee access to third-party applications.

## Core Capabilities

- **Google Workspace SSO**: Employee authentication with JWT tokens
- **Google Workspace Group Sync**: Active group/member sync with permission management (advanced features like conflict resolution and rollback need DB migration)
- **Three-Factor Criticality Classification**: Intelligent risk assessment based on data sensitivity, tool type, and business criticality
- **Multiple System Owners**: Support for multiple owners per application using PostgreSQL arrays
- **Access Requests**: Dual approval workflow (manager + owner) with time-bound access
- **Real-time Risk Assessment**: Dynamic criticality calculation with automatic access duration limits
- **Google Workspace Group-Based Access Control**: Application roles mapped to Google groups with Terraform-managed membership; admin UI for role-to-group mapping with automatic revocation on group changes
- **GitHub Integration**: API client for team/org membership management (used by Terraform sync)
- **Terraform Integration**: Active background sync worker for infrastructure-as-code role management
- **Expiration & Revocation**: Automated access expiration (every 5 min) with NATS JetStream-based revocation pipeline; smart detection of new-app vs role-change scenarios; Google Admin SDK group removal with retry
- **Permission Sync**: Workspace group-based admin permissions (hourly background sync + login-time sync)
- **Audit Logging**: Compliance trail with access history, filtering by action/resource/date/user, and CSV export
- **Admin Group Scripts UI**: Dynamic gcloud command generation with copy-to-clipboard

## Tech Stack

**Backend:** Go 1.25 with GORM, PostgreSQL, NATS JetStream, and RESTful API
**Frontend:** Next.js 16.1.6 with TypeScript, Tailwind CSS, and **Bun runtime** for optimized performance
**Database:** PostgreSQL with raw SQL migrations (bootstrap + incremental), array support, and GIN indexes
**Infrastructure:** Terraform, GitHub Actions
**Authentication:** Google OAuth2 with JWT and refresh tokens
**Development Tools:** Bun package manager, oxlint for fast linting, built-in test runner

## Quick Start

### **Current Status: Fully Functional**
Both backend and frontend servers are running with the complete three-factor criticality classification system implemented.
All commands assume that you are within the project root.

```bash
# 1. Start PostgreSQL and NATS containers using docker compose
docker compose up

# 2. Start the Backend from project root (Go server on :8080) with PostgreSQL backend
cd backend
go run ./cmd/server

# 3. Start the Frontend from project root (Next.js on :3000, optimized with Bun)
cd frontend
bun run dev

# 4. Access the Application
Frontend: http://localhost:3000
Backend API: http://localhost:8080/api/v1/
```

### **Database Access**
PostgreSQL runs inside a Docker container (not as a local service). To run SQL queries, use `docker exec`:
```bash
# Interactive psql session
docker exec -it $(docker ps -q --filter "ancestor=postgres:15" --filter "publish=5432") psql -U gatekeeper -d gatekeeper

# Run a single query
docker exec $(docker ps -q --filter "ancestor=postgres:15" --filter "publish=5432") psql -U gatekeeper -d gatekeeper -c "SELECT * FROM users LIMIT 5;"

# Test database (port 5433)
docker exec $(docker ps -q --filter "ancestor=postgres:15" --filter "publish=5433") psql -U gatekeeper -d gatekeeper_test
```
**Do NOT use `psql -h localhost`** — the psql client may not be installed locally. Always use `docker exec`.
### **Critical: Backend Compilation & Restart**
When making changes to backend code, **always** verify compilation and restart the running server. If the backend server is running, it **must** be restarted after any Go code changes for them to take effect:

```bash
# After any Go code changes:
cd backend
go build ./cmd/server  # Verify compilation
# Then kill the running server process and restart:
go run ./cmd/server    # Restart server
```

**Note**: Database migrations run automatically on startup via embedded raw SQL. Fresh installs execute the bootstrap migration (`000000_bootstrap.up.sql`) which creates all 39 tables. Existing databases run incremental migrations. GORM is used as a query layer only (not for schema management) to preserve UUID column types.

### **Development Setup (First Time)**

```bash
# 1. Initialize backend dependencies
cd backend
go mod tidy

# 2. Install frontend dependencies
cd ../frontend
bun install

# 3. Optional: Set up Google OAuth
# Place gatekeeper-oauth.json in backend/ for authentication
```

## Documentation

- **[Architecture](docs/architecture.md)** - System design, components, and data flow
- **[Database Schema](docs/database-schema.md)** - Complete database design with migrations
- **[API Endpoints](docs/api-endpoints.md)** - RESTful API reference with multiple owners support
- **[Integrations](docs/integrations.md)** - Google, Rippling, GitHub clients
- **[Deployment](docs/deployment.md)** - Docker, CI/CD, and production setup
- **[Development Guide](docs/development-guide.md)** - Step-by-step build instructions
- **[Group-Based Access Control](docs/group-based-access-control.md)** - Google Workspace group integration, setup, and testing
- **[Future Business Impact Assessment](docs/future-business-impact-assessment.md)** - Data-driven impact analysis service plan
- **[Risk Classification System](docs/critical-classification-system.md)** - Data-driven system for deriving application risk profiles

## Project Structure

```
gatekeeper/
├── backend/              # Go HTTP server
│   ├── cmd/server/      # Application entry point
│   ├── internal/        # Private application code
│   ├── pkg/            # Public libraries
│   └── migrations/      # Database migrations
├── frontend/            # Next.js application
├── terraform/          # Infrastructure as code
└── docs/              # Detailed documentation
```

## Implementation Status

**Completed & Active**
1. **Foundation**: Database models, repositories, SQL-based migrations (UUID-compatible)
2. **Authentication**: Google OAuth2, JWT tokens, refresh token management
3. **Core API**: Users, applications, roles CRUD with RESTful endpoints
4. **Three-Factor Criticality**: Complete risk assessment system with real-time preview
5. **Frontend**: Full Next.js app — all pages functional with API integration (Shadcn/ui, sidebar layout)
6. **Multiple System Owners**: PostgreSQL array-based with GIN indexes
7. **Access Requests**: Dual approval workflow (manager + owner), cancellation, role assignment on approval; approval creates pending provisioning status for IT fulfillment
8. **Audit Logging**: Events logged throughout codebase, paginated viewing (admin sees all, users see own)
9. **Group-Based Access Control**: Application roles mapped to Google Workspace groups; GCP groups are read-only data sources (IT manages groups directly in Google Workspace); workspace group applications and roles are hidden from user-facing APIs (access requests, dashboard)
10. **Terraform Integration**: Background sync worker reads terraform outputs; GCP module uses data sources (read-only), GitHub module manages teams via resources; sync auto-creates ApplicationGroupMappings
11. **Expiration & Revocation Service**: Background job (every 5 min) auto-expires overdue access; publishes revocation events via NATS JetStream when user loses all roles in an app (new-app access); skips revocation when user has other active roles (role change); revocation consumer removes users from Google Workspace groups via Admin SDK with exponential backoff retry (1m/5m/25m); audit trail for queued/completed/failed/skipped revocations
12. **Permission Sync**: Workspace `gatekeeper-admins` group syncs to System Administrator (hourly + on login)
13. **GitHub Client**: Team/org membership management API client (used by Terraform sync)
14. **Google Workspace Core Sync**: Full sync on startup + manual triggers via admin UI; group and member sync to local DB, 10+ active API endpoints

15. **Advanced Approval Workflows**: Multi-step chains, group-based approvers, delegation, analytics (15 routes registered)
16. **Rollback System**: Multi-stage rollback with approval gates, snapshot management (15 routes registered)
17. **Conflict Resolution**: Full conflict detection, resolution rules, notifications (25+ routes registered)
18. **Delta Sync**: Incremental sync with state tracking and efficiency metrics
19. **Auto-Provisioning**: Group-to-application mappings, provisioning rules, jobs, and events

20. **Workspace Frontend Pages**: Three admin-only pages (`/admin/workspace/groups`, `/admin/workspace/org-units`, `/admin/integrations/sync`) with API client and sidebar navigation
21. **Role Group Mapping UI**: Admin UI on applications page to create/edit roles with Google Workspace group assignments; changing a role's group automatically revokes all active user_roles for that role; group badges displayed on role cards

22. **Audit Log Enhancements**: Filtering by action, resource type, date range, and user; server-side CSV export with 10k row limit; filter bar UI with Apply/Clear controls

23. **Integration Sync Redesign**: Terraform CI webhook for sync, unified sync page at `/admin/integrations/sync` with multi-provider health dashboard; Settings integrations section removed; routes migrated from `/admin/terraform/*` to `/admin/integrations/*`

24. **Revocation Monitoring Dashboard**: Admin-only view at `/admin/revocations` with pipeline health summary (completed/failed/queued/skipped/resolved counts, NATS connectivity), filterable event history table, and 30-second auto-refresh
25. **Revocation Retry & Resolve Actions**: Admins can retry failed revocation events (re-publishes to NATS) or mark them as manually resolved; actions column on dashboard with confirmation guards

26. **Drift Detection**: Background scan (every 30 min, configurable) compares GitHub team memberships against mapped Google Workspace groups; admin dashboard at `/admin/drift` with summary cards, filterable event table, and remediation actions (remove from GitHub, approve, ignore); manual scan trigger; audit logging for all actions

**Planned**
27. **Rippling HRIS Integration**: HR data sync (not implemented — empty directory)
28. **Advanced Features**: Role inheritance, temporary access, emergency overrides

## Current Features & Usage

### **Application Management**
- **Create Applications**: Use three-factor classification with real-time risk preview
- **Smart Defaults**: External tools with "important" business impact
- **Risk Visualization**: Color-coded criticality levels (Critical=red, Sensitive=orange, Standard=green)
- **Role Group Mapping**: Admins can assign Google Workspace groups to roles during creation or via edit; changing a group triggers automatic revocation of all active access for that role

### **Access Control**
- **Multiple System Owners**: Each application can have multiple owners for distributed responsibility
- **Dual Approval**: Both manager and application owner must approve requests
- **Time-bound Access**: Automatic expiration based on calculated risk levels
- **Audit Trail**: Complete history of access grants, denials, and expirations

### **Development**
- **Full TypeScript**: Strict typing with real-time frontend/backend sync
- **Database**: Raw SQL migrations with bootstrap schema and GORM query layer
- **API First**: RESTful endpoints with consistent error handling
- **Performance**: Bun runtime with 20x faster installs and 100x faster linting

## Bun Performance

**Key Commands:**
```bash
bun run dev      # Development server
bun run test     # Testing with coverage
bun run lint     # Fast linting (14ms)
bun run build    # Production build
```

## Next Steps

1. **Rippling HRIS Integration**: Implement HR data sync (currently empty directory)
2. **Integration Testing**: Test with real Google Workspace data

## Implementation Patterns

**Multiple System Owners**: PostgreSQL arrays with GIN indexes for O(log n) performance. Pattern supports multiple owners per application without junction tables. Extends to other multi-value relationships (reviewers, notifications, etc.).

## Workspace Integration Status

### **Currently Active**
- Workspace client, repositories, sync service, and handlers are initialized in `main.go`
- 57+ API endpoints live and serving traffic (groups, org-units, sync, conflicts, rollback, approval workflows, delegations, role group mappings)
- Permission sync runs as a background job (hourly) and on every login
- Core group sync works end-to-end
- Conflict resolution (25+ endpoints), rollback system (15 endpoints), advanced approval workflows (15 endpoints), delta sync — all active
- Auto-provisioning with group-to-application mappings

### **Configuration Requirements**
```bash
GOOGLE_SERVICE_ACCOUNT_FILE=/path/to/service-account.json
GOOGLE_ADMIN_EMAIL=admin@yourdomain.com
GOOGLE_DOMAIN=yourdomain.com

# NATS (auto-revocation pipeline)
NATS_URL=nats://localhost:4222          # Empty to disable NATS
GOOGLE_GROUP_AUTO_REVOKE=false          # Set true to enable real Google group removal

# Integration sync webhook
TERRAFORM_WEBHOOK_SECRET=your-shared-secret  # Authenticates CI webhook calls

# Drift detection
DRIFT_SCAN_ENABLED=false                     # Set true to enable background drift scanning
DRIFT_SCAN_INTERVAL=30m                      # Scan interval (default: 30m)
```
