# Gatekeeper Development Guide

## 🚀 **Current Status: Production Ready**

Gatekeeper is **fully functional** with a complete three-factor criticality classification system, dual approval workflows, and real-time UI. This guide shows how to set up, run, and extend the existing application.

## Prerequisites

- **Go 1.25+** (for backend)
- **Bun 1.3+** (for frontend - replaces Node.js for optimal performance)
- **Docker & Docker Compose** (for PostgreSQL database)

### Not in use yet
- **Git** (for version control)

## 🏃 Quick Start (Existing Application)

### 1. Start PostgreSQL Docker Container

```bash
docker compose up
```

**Output:**
```
[+] Running 1/1
 ✔ Container gatekeeper-postgres-1  Started
PostgreSQL is ready on localhost:5432
```

### 2. Start the Backend Server

```bash
cd backend
go run ./cmd/server
```

**Output:**
```
Connected to PostgreSQL database: postgres://gatekeeper:development@localhost:5432/gatekeeper
Starting Gatekeeper server v0.1.0 on :8080
Environment: development
```

### 3. Start the Frontend Server

```bash
cd frontend
bun run dev
```

### 4. Access the Application

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080/api/v1/
- **Health Check**: http://localhost:8080/health
- **Database**: PostgreSQL on localhost:5432

## 🔧 Development Setup (First Time)

### Backend Dependencies

```bash
cd backend
go mod tidy  # Install all Go dependencies
```

### Frontend Dependencies

```bash
cd frontend
bun install  # Install all dependencies (20x faster than npm!)
```

### Environment Configuration

#### Backend Environment (Optional)
```bash
# backend/.env (already configured)
PORT=8080
ENV=development

# Database Configuration (defaults to PostgreSQL)
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=gatekeeper
DB_PASSWORD=development
DB_NAME=gatekeeper

# Optional: Google OAuth (for authentication)
GOOGLE_CLIENT_ID=your-client-id.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=your-client-secret
GOOGLE_REDIRECT_URL=http://localhost:8080/api/v1/auth/google/callback
```

#### Frontend Environment (Optional)
```bash
# frontend/.env.local (if needed)
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1
```

## 🏗️ Current Architecture

### Backend Structure
```
backend/
├── cmd/server/           # ✅ Application entry point
├── internal/
│   ├── handlers/         # ✅ HTTP request handlers
│   ├── models/          # ✅ Domain models with three-factor classification
│   ├── repositories/    # ✅ Data access layer
│   ├── services/        # ✅ Business logic
│   ├── middleware/      # ✅ HTTP middleware (auth, CORS, etc.)
│   └── integrations/    # ✅ External API clients
├── pkg/
│   └── response/        # ✅ JSON response helpers
└── go.mod              # ✅ Dependencies
```

### Frontend Structure
```
frontend/
├── src/
│   ├── app/            # ✅ Next.js app router pages
│   ├── components/     # ✅ React components
│   └── lib/           # ✅ Utilities and types
├── tailwind.config.ts  # ✅ Tailwind CSS configuration
└── package.json       # ✅ Dependencies
```

## ⚡ Bun Performance Optimizations

Gatekeeper's frontend leverages Bun for maximum development performance:

### 🚀 Performance Improvements
- **Package Installation**: 20x faster (313ms vs 5-10s with npm)
- **Development Server**: Consistent 400-550ms startup with Bun runtime
- **Linting**: 100x faster with oxlint (14ms vs 2-5s with ESLint)
- **Testing**: Built-in test runner with coverage in 80ms
- **Bundle Size**: 66% reduction with native bundling (366KB vs 1.06MB)

### 🛠️ Bun-Specific Commands

#### Development
```bash
bun run dev          # Standard Next.js with Bun runtime (recommended)
bun run dev:bun      # Native Bun bundling (fastest development mode)
```

#### Testing & Quality
```bash
bun test             # Run all tests with built-in runner
bun test --watch     # Watch mode with hot reloading
bun test --coverage  # Generate coverage reports
bun run lint         # Fast oxlint checking (665 built-in rules)
bun run lint:fix     # Auto-fix lint issues
```

#### Analysis & Build
```bash
bun run build        # Production build with optimizations
bun run analyze      # Bundle size analysis and recommendations
bun install          # Lightning-fast dependency installation
```

### 📊 Bundle Analysis
Run `bun run analyze` for detailed performance insights:
- Next.js vs Bun native bundle comparison
- File type breakdown (JS, CSS, assets)
- Performance recommendations
- Size optimization suggestions

### 🔧 Advanced Configuration
- **bunfig.toml**: Optimized Bun configuration with JSX transforms
- **Native TypeScript**: No compilation step needed
- **Module splitting**: Improved load performance
- **Asset optimization**: Efficient handling of images and static files

## 🎯 Three-Factor Criticality System

The core feature that automatically determines application risk levels:

### Implementation Files
- **Backend Logic**: `backend/internal/models/application.go`
  - `DetermineCriticality()` function
  - Risk matrix calculations
  - Duration assignments

- **Frontend Logic**: `frontend/src/lib/types.ts`
  - `calculateCriticality()` function
  - Real-time UI updates
  - Type definitions

### Testing the System

1. **Visit**: http://localhost:3000/applications
2. **Click**: "Add" button (admin users only)
3. **Select**: Tool Type, Data Sensitivity, Business Impact
4. **Observe**: Real-time criticality and duration preview

### Example Classifications
```
External + PII + Mission-Critical      → Critical (12h)
External + Source Code + Important     → Critical (24h)
Internal + Infrastructure + Important  → Sensitive (1wk)
Internal + Public + Nice-to-Have       → Standard (3wk)
```

## 🔍 Database Schema

**Migrations**: Database schema is automatically created on startup via embedded raw SQL. Fresh installs run the bootstrap migration (`000000_bootstrap.up.sql`); existing databases run incremental migrations. GORM is used as a query layer only.

**Location**: PostgreSQL Docker container on `localhost:5432`

**Connection String**: `postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable`

**Key Tables**:
- `users` - Employee data with manager hierarchy
- `applications` - Apps with three-factor classification
- `roles` - Application-specific roles
- `access_requests` - Requests with dual approval
- `audit_logs` - Complete audit trail

**View Schema**:
```bash
# Connect to PostgreSQL container
docker exec -it gatekeeper-postgres-1 psql -U gatekeeper -d gatekeeper

# View all tables
\dt

# Describe specific table
\d users

# Exit psql
\q
```

**Alternative: Query from host**:
```bash
# List all tables
docker exec -it gatekeeper-postgres-1 psql -U gatekeeper -d gatekeeper -c "\dt"

# View table schema
docker exec -it gatekeeper-postgres-1 psql -U gatekeeper -d gatekeeper -c "\d applications"
```

## 🧪 Testing & Validation

### Backend Tests
```bash
cd backend
go test ./...
go fmt ./...
go vet ./...
```

### Frontend Tests
```bash
cd frontend
bun run test           # Built-in test runner (80ms with coverage!)
bun run test:watch     # Watch mode testing
bun run lint           # oxlint (100x faster - 14ms vs 2-5s)
bun run lint:fix       # Auto-fix lint issues
bun run build          # Optimized production build
bun run analyze        # Bundle size analysis
```

### Manual Testing
1. **Create Application**: Test three-factor classification
2. **Request Access**: Test dual approval workflow
3. **API Endpoints**: Test with curl or Postman

### Example API Call
```bash
curl http://localhost:8080/api/v1/applications | jq
```

## 🚀 Extending the Application

### Adding New Features

1. **Models**: Add to `backend/internal/models/`
2. **Repositories**: Add data access in `backend/internal/repositories/`
3. **Handlers**: Add API endpoints in `backend/internal/handlers/`
4. **Frontend**: Add pages/components in `frontend/src/`

### Adding New Integrations

1. **Create client**: `backend/internal/integrations/newservice/`
2. **Add configuration**: Update config structures
3. **Add service**: `backend/internal/services/newservice_service.go`
4. **Wire up**: Add to main server initialization

### Modifying Three-Factor Classification

1. **Backend**: Update `DetermineCriticality()` in `backend/internal/models/application.go`
2. **Frontend**: Update `calculateCriticality()` in `frontend/src/lib/types.ts`
3. **Validation**: Update validation functions in `backend/internal/models/validation.go`

## 📚 Documentation References

- **[API Endpoints](api-endpoints.md)** - Complete API reference
- **[Database Schema](database-schema.md)** - Database structure
- **[Architecture](architecture.md)** - System design
- **[Three-Factor System](critical-system-classification.md)** - Criticality logic

## 🐛 Troubleshooting

### Backend Issues

**Port Already in Use**:
```bash
lsof -ti:8080 | xargs kill  # Kill process using port 8080
```

**Database Issues**:
```bash
# Stop and remove containers
docker compose down

# Remove database volume (reset database)
docker compose down -v

# Restart fresh
docker compose up
```

**Database Connection Issues**:
```bash
# Check if PostgreSQL container is running
docker ps | grep postgres

# View PostgreSQL logs
docker compose logs postgres

# Restart PostgreSQL container
docker compose restart
```

### Frontend Issues

**Port Conflicts**:
```bash
pkill -f "next dev"        # Kill existing Next.js process
```

**Dependency Issues**:
```bash
rm -rf node_modules bun.lockb
bun install
```

### Development Tips

1. **Hot Reload**: Both servers support hot reloading
2. **API Testing**: Use browser dev tools or Postman
3. **Database Inspection**: Use PostgreSQL clients (psql, pgAdmin, DBeaver)
4. **Logs**: Check terminal output for errors
5. **TypeScript**: Use IDE with TypeScript support
6. **Docker**: Keep containers running during development for best performance

## 🎯 Next Development Priorities

### Completed ✅
- Three-factor criticality classification
- Real-time UI with live previews
- Dual approval workflow (manager + owner)
- PostgreSQL database with raw SQL migrations and Docker deployment
- RESTful API with proper error handling
- TypeScript frontend with Tailwind CSS
- **Bun performance optimization**: 20x faster installs, 66% smaller bundles, built-in testing
- **Modern tooling**: oxlint for lightning-fast linting, native TypeScript support

### In Progress 🚧
- Access request implementation completion
- Audit logging enhancement

### Planned 📋
- Google Workspace integration
- Google Workspace user field sync
- GitHub teams integration
- Terraform role management
- Advanced reporting and analytics

---

**Questions?** Check the other documentation files or test the live application at http://localhost:3000!
