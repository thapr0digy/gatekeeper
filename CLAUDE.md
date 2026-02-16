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
- **Google Workspace Group-Based Access Control**: Application roles mapped to Google groups with Terraform-managed membership
- **GitHub Integration**: API client for team/org membership management (used by Terraform sync)
- **Terraform Integration**: Active background sync worker for infrastructure-as-code role management
- **Expiration Service**: Automated access expiration (runs every 5 minutes)
- **Permission Sync**: Workspace group-based admin permissions (hourly background sync + login-time sync)
- **Audit Logging**: Compliance trail with access history (view-only, no export)
- **Admin Group Scripts UI**: Dynamic gcloud command generation with copy-to-clipboard

## Tech Stack

**Backend:** Go 1.25 with GORM, PostgreSQL, and RESTful API
**Frontend:** Next.js 16.1.6 with TypeScript, Tailwind CSS, and **Bun runtime** for optimized performance
**Database:** PostgreSQL with auto-migrations, array support, and GIN indexes
**Infrastructure:** Terraform, GitHub Actions
**Authentication:** Google OAuth2 with JWT and refresh tokens
**Development Tools:** Bun package manager, oxlint for fast linting, built-in test runner

## Quick Start

### **Current Status: Fully Functional**
Both backend and frontend servers are running with the complete three-factor criticality classification system implemented.
All commands assume that you are within the project root.

```bash
# 1. Start the PostgreSQL Docker container using docker compose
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
### **Critical: Backend Compilation**
When making changes to backend code, **always** make sure to recompile the backend code and restart the server:

```bash
# After any Go code changes:
cd backend
go build ./cmd/server  # Test compilation
go run ./cmd/server    # Restart server
```

**Note**: Workspace group sync and permission sync are active. Advanced workspace features (conflict resolution, rollback, approval workflows) have complete code but need their DB models added to AutoMigrate.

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
1. **Foundation**: Database models, repositories, auto-migrations with GORM
2. **Authentication**: Google OAuth2, JWT tokens, refresh token management
3. **Core API**: Users, applications, roles CRUD with RESTful endpoints
4. **Three-Factor Criticality**: Complete risk assessment system with real-time preview
5. **Frontend**: Full Next.js app — all pages functional with API integration (Shadcn/ui, sidebar layout)
6. **Multiple System Owners**: PostgreSQL array-based with GIN indexes
7. **Access Requests**: Dual approval workflow (manager + owner), cancellation, role assignment on approval
8. **Audit Logging**: Events logged throughout codebase, paginated viewing (admin sees all, users see own)
9. **Group-Based Access Control**: Application roles mapped to Google Workspace groups (GitHub pilot)
10. **Terraform Integration**: Background sync worker, tfvars generation, GitHub PR automation
11. **Expiration Service**: Background job (every 5 min) auto-expires overdue access
12. **Permission Sync**: Workspace `gatekeeper-admins` group syncs to System Administrator (hourly + on login)
13. **GitHub Client**: Team/org membership management API client (used by Terraform sync)
14. **Google Workspace Core Sync**: Group and member sync to local DB, 10+ active API endpoints

**Code Complete — Needs DB Migration to Activate**
15. **Advanced Approval Workflows**: Multi-step chains, group-based approvers, delegation, analytics (15 routes registered)
16. **Rollback System**: Multi-stage rollback with approval gates, snapshot management (15 routes registered)
17. **Conflict Resolution**: Full conflict detection, resolution rules, notifications (25+ routes registered)
18. **Delta Sync**: Incremental sync with state tracking and efficiency metrics

**Planned**
19. **Rippling HRIS Integration**: HR data sync (not implemented — empty directory)
20. **Workspace Frontend Pages**: Backend endpoints live, frontend components exist but no pages/API client wired
21. **Audit Log Enhancements**: Filtering by resource/action/date, export/download
22. **Advanced Features**: Role inheritance, temporary access, emergency overrides

## Current Features & Usage

### **Application Management**
- **Create Applications**: Use three-factor classification with real-time risk preview
- **Smart Defaults**: External tools with "important" business impact
- **Risk Visualization**: Color-coded criticality levels (Critical=red, Sensitive=orange, Standard=green)

### **Access Control**
- **Multiple System Owners**: Each application can have multiple owners for distributed responsibility
- **Dual Approval**: Both manager and application owner must approve requests
- **Time-bound Access**: Automatic expiration based on calculated risk levels
- **Audit Trail**: Complete history of access grants, denials, and expirations

### **Development**
- **Full TypeScript**: Strict typing with real-time frontend/backend sync
- **Database**: GORM auto-migrations with foreign key constraints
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

### **Activate Advanced Workspace Features**
These features have complete backend code and registered routes — they just need their models added to AutoMigrate in `main.go`:
1. Add missing models to AutoMigrate (ApprovalWorkflow, WorkspaceRollbackSnapshot, WorkspaceConflictRule, etc.)
2. Restart backend to create tables
3. All 55+ advanced endpoints become functional immediately

### **Build Workspace Frontend**
Backend is live but frontend has no workspace pages:
1. Create pages: `/workspace/groups`, `/workspace/org-units`, `/workspace/sync`
2. Add workspace API client methods to `frontend/src/lib/api.ts`
3. Wire existing workspace components (`frontend/src/components/workspace/`) into pages
4. Add workspace navigation items to sidebar

### **Other Priorities**
5. **Rippling HRIS Integration**: Implement HR data sync (currently empty directory)
6. **Audit Log Enhancements**: Add filtering, date range, export
7. **Expiration → Revocation**: Wire expiration service to actually trigger Terraform/GitHub revocation (currently just logs)
8. **Integration Testing**: Test with real Google Workspace data

## Implementation Patterns

**Multiple System Owners**: PostgreSQL arrays with GIN indexes for O(log n) performance. Pattern supports multiple owners per application without junction tables. Extends to other multi-value relationships (reviewers, notifications, etc.).

## Workspace Integration Status

### **Currently Active**
- Workspace client, repositories, sync service, and handlers are initialized in `main.go`
- 10+ group/org-unit/sync API endpoints are live and serving traffic
- Permission sync runs as a background job (hourly) and on every login
- Core group sync works end-to-end

### **Needs DB Migration Only**
Advanced features have complete code (services, handlers, routes registered) but their models are not in AutoMigrate:
- Conflict resolution (25+ endpoints, 1,051-line service)
- Rollback system (15 endpoints, 908-line service)
- Advanced approval workflows (15 endpoints, 663-line service)
- Delta sync with state tracking

### **Configuration Requirements**
```bash
GOOGLE_SERVICE_ACCOUNT_FILE=/path/to/service-account.json
GOOGLE_ADMIN_EMAIL=admin@yourdomain.com
GOOGLE_DOMAIN=yourdomain.com
```
