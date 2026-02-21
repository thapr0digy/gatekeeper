# Gatekeeper System Architecture

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Frontend Layer                        │
│            (Next.js/React with Tailwind)                     │
└───────────────┬─────────────────────────────────────────────┘
                │
┌───────────────▼─────────────────────────────────────────────┐
│                     API Gateway Layer                        │
│                  (Go HTTP Server)                            │
└───────────────┬─────────────────────────────────────────────┘
                │
    ┌───────────┼───────────┬──────────────┬─────────────┐
    │           │           │              │             │
┌───▼────┐ ┌───▼────┐ ┌───▼──────┐ ┌─────▼─────┐ ┌────▼────┐
│ Google │ │Rippling│ │  GitHub  │ │ Terraform │ │Database │
│Workspace││  API   │ │   API    │ │  Backend  │ │(Postgres│
│  Auth  │ │        │ │          │ │           │ │SQL)     │
└────────┘ └────────┘ └──────────┘ └───────────┘ └─────────┘
```

## Technology Stack

### Frontend
- **Next.js 16.1.6** (React framework with App Router and Turbopack)
- **TypeScript** with strict type checking
- **Tailwind CSS** for styling
- Real-time state management with React hooks
- Live criticality calculation with instant UI updates
- Form validation and error handling

### Backend
- **Go 1.25**
- **Standard library net/http** (no external router frameworks)
- **GORM** for database ORM (query layer only, raw SQL migrations)
- **PostgreSQL** database with foreign key constraints
- **Three-factor criticality classification** system
- **JWT** authentication with refresh tokens
- **Real-time risk assessment** with automatic duration calculation
- **Dual approval workflow** (manager + application owner)

### Infrastructure
- Terraform for role/permission management
- GitHub Actions for CI/CD

### External Integrations
- Google Workspace Admin SDK
- Rippling HRIS API
- GitHub API

## Backend Architecture (Go)

### Clean Architecture Layers

```
cmd/
└── server/
    └── main.go                 # Entry point, HTTP server setup

internal/
├── handlers/                   # HTTP request handlers
│   ├── auth.go
│   ├── users.go
│   ├── applications.go
│   ├── access_requests.go
│   └── audit_logs.go
├── services/                   # Business logic layer
│   ├── sync_service.go
│   ├── deactivation_service.go
│   ├── notification_service.go
│   └── audit_service.go
├── repositories/               # Data access layer
│   ├── user_repository.go
│   ├── application_repository.go
│   ├── role_repository.go
│   └── access_request_repository.go
├── models/                     # Domain models
│   ├── user.go
│   ├── application.go
│   ├── role.go
│   ├── access_request.go
│   └── audit_log.go
├── middleware/                 # HTTP middleware
│   ├── auth.go                # JWT validation
│   ├── cors.go                # CORS headers
│   └── logging.go             # Request logging
└── integrations/              # External API clients
    ├── google/
    ├── rippling/
    ├── github/

pkg/                           # Public packages
├── config/                    # Configuration management
└── response/                  # JSON response helpers
```

### Standard Library HTTP Pattern

All HTTP handlers use the standard library signature:
```go
func HandlerName(w http.ResponseWriter, r *http.Request)
```

Middleware uses the pattern:
```go
func MiddlewareName(next http.Handler) http.Handler
```

No external routers (Gin, Chi, etc.) - pure Go standard library.

## Three-Factor Criticality Classification System

### Architecture Overview
The system automatically determines application risk levels using three factors:

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────────┐
│ Data Sensitivity │    │    Tool Type     │    │ Business Criticality │
│                 │    │                  │    │                     │
│ • PII/PHI       │    │ • Internal       │    │ • Mission-Critical  │
│ • Financial     │    │ • External       │    │ • Important         │
│ • Source Code   │    │                  │    │ • Nice-to-Have      │
│ • Credentials   │    │                  │    │                     │
└─────────┬───────┘    └─────────┬────────┘    └──────────┬──────────┘
          │                      │                        │
          └──────────────────────┼────────────────────────┘
                                 ▼
                    ┌─────────────────────────┐
                    │ DetermineCriticality()  │
                    │                         │
                    │ • Base Risk Matrix      │
                    │ • Business Modifiers    │
                    │ • Duration Calculation  │
                    └─────────────────────────┘
                                 ▼
                    ┌─────────────────────────┐
                    │ Final Risk Assessment   │
                    │                         │
                    │ • Critical (12h-36h)   │
                    │ • Sensitive (3d-10d)   │
                    │ • Standard (2wk-3wk)   │
                    └─────────────────────────┘
```

### Risk Calculation Logic
1. **Base Risk Assessment**: Data Sensitivity × Tool Type → Base Level
2. **Business Elevation**: Mission-Critical apps get +1 risk level
3. **Duration Modifiers**: Mission-Critical (-50%), Nice-to-Have (+50%)
4. **Regulatory Minimums**: External regulatory data gets minimum 12h windows

### Real-time UI Integration
- Frontend `calculateCriticality()` function mirrors backend logic
- Live preview updates as user selects dropdown options
- Color-coded badges (Critical=red, Sensitive=orange, Standard=green)
- Instant duration display with unit formatting (12h, 3d, 2wk)

## Data Flow

### Application Creation Flow (with Three-Factor Classification)
```
1. User opens create application modal (Frontend)
   ↓
2. User selects Tool Type, Data Sensitivity, Business Criticality
   ↓
3. Frontend calculates risk in real-time (calculateCriticality())
   ↓
4. User sees live preview of criticality level and max duration
   ↓
5. POST /api/v1/applications (Backend Handler)
   ↓
6. Backend runs DetermineCriticality() validation
   ↓
7. Sets derived criticality_level and max_access_duration_hours
   ↓
8. Saves to database with all classification fields
   ↓
9. Returns ApplicationWithExpiration response
```

### Access Request Flow
```
1. User opens access request form (Frontend)
   ↓
2. GET /api/v1/applications returns only user-facing apps
   (google_workspace apps are excluded from the list)
   ↓
3. User selects application and role, submits request
   ↓
4. POST /api/v1/access-requests (Backend Handler)
   ↓
5. Validate expiration against application max duration
   ↓
6. Save to database (Repository Layer)
   ↓
7. Determine approvers: manager + application owner (Service Layer)
   ↓
8. Send notifications (Notification Service)
   ↓
9. Create audit log (Audit Service)
   ↓
10. Return response to user
```

### Deactivation Flow (Automated)
```
1. Rippling Sync Job runs (Cron)
   ↓
2. Detects employee status = "terminated"
   ↓
3. Triggers DeactivationService
   ↓
4. Revoke GitHub access (GitHub Client)
   ↓
5. Revoke all system roles (Repository)
   ↓
6. Mark user inactive (Repository)
   ↓
7. Create audit log (Audit Service)
```

## Key Design Decisions

1. **Standard Library HTTP**: No framework dependencies, better long-term stability
2. **Clean Architecture**: Clear separation of concerns (handlers → services → repositories)
3. **Repository Pattern**: Abstracts data access, makes testing easier
4. **Dependency Injection**: All dependencies passed explicitly via constructors
5. **Middleware Chain**: Composable middleware for auth, CORS, logging
6. **Context Propagation**: User info passed through request context
7. **JSON Responses**: Helper functions for consistent API responses

## Security Architecture

### Authentication Flow
1. User clicks "Login with Google"
2. Frontend redirects to `/api/v1/auth/google/login`
3. Backend initiates OAuth flow with Google
4. Google redirects back to `/api/v1/auth/google/callback`
5. Backend validates OAuth token
6. Backend syncs user to database
7. Backend generates JWT token
8. Frontend stores JWT in memory/localStorage
9. Frontend includes JWT in Authorization header for all requests
10. Middleware validates JWT on each protected route

### Authorization
- JWT contains user ID
- Middleware extracts user ID and adds to request context
- Handlers/services check permissions based on user ID
- Managers can approve requests for their direct reports
- Application owners can approve requests for their apps
- Admins have full access

## Scalability Considerations

### Horizontal Scaling
- Stateless backend (JWT, no server sessions)
- Can run multiple backend instances behind load balancer
- Shared state via database if needed

### Database
- Connection pooling in GORM
- Indexes on frequently queried columns
- Separate read replicas for reporting if needed

### Background Jobs
- Cron scheduler for periodic syncs
- Job queue (optional) for async processing
- Idempotent job handlers

## Monitoring & Observability

- Structured logging (JSON format)
- Request ID propagation
- Error tracking
- Metrics collection (response times, error rates)
- Health check endpoint `/health`
