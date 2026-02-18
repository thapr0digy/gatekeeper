# Deployment Guide

Production deployment guide for Gatekeeper.

## Prerequisites

- PostgreSQL database (Docker or managed service)
- Kubernetes cluster (optional, for production)
- Domain name with SSL certificate
- CI/CD pipeline (GitHub Actions)

## Environment-Specific Configuration

### Development
```bash
ENV=development
DATABASE_URL=postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable
POSTGRES_PASSWORD=development
CORS_ALLOWED_ORIGINS=http://localhost:3000
```

### Staging
```bash
ENV=staging
DATABASE_URL=postgres://gatekeeper:${POSTGRES_PASSWORD}@postgres:5432/gatekeeper?sslmode=require
POSTGRES_PASSWORD=<secure-staging-password>
CORS_ALLOWED_ORIGINS=https://staging.gatekeeper.example.com
```

### Production
```bash
ENV=production
DATABASE_URL=postgres://gatekeeper:${POSTGRES_PASSWORD}@postgres:5432/gatekeeper?sslmode=require
POSTGRES_PASSWORD=<secure-production-password>
CORS_ALLOWED_ORIGINS=https://app.gatekeeper.example.com
```

## Docker Deployment

### Backend Dockerfile

See `docs/FULL_REFERENCE.md` for complete Dockerfile (around line 1250).

```dockerfile
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/server .
# Note: migrations are embedded in the binary via Go embed.FS
EXPOSE 8080
CMD ["./server"]
```

### Frontend Dockerfile

```dockerfile
FROM oven/bun:1-alpine AS builder
WORKDIR /app
COPY package.json bun.lockb ./
RUN bun install --frozen-lockfile
COPY . .
RUN bun run build

FROM oven/bun:1-alpine
WORKDIR /app
COPY --from=builder /app/.next ./.next
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/package.json ./package.json
EXPOSE 3000
CMD ["bun", "run", "start"]
```

### Docker Compose Deployment

Gatekeeper requires PostgreSQL. Use Docker Compose for easy local/staging deployment:

```yaml
version: '3.8'
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: gatekeeper
      POSTGRES_USER: gatekeeper
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    volumes:
      - postgres-data:/var/lib/postgresql/data
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U gatekeeper"]
      interval: 10s
      timeout: 5s
      retries: 5

  backend:
    build: ./backend
    environment:
      DATABASE_URL: postgres://gatekeeper:${POSTGRES_PASSWORD}@postgres:5432/gatekeeper?sslmode=disable
      CORS_ALLOWED_ORIGINS: http://localhost:3000
    ports:
      - "8080:8080"
    depends_on:
      postgres:
        condition: service_healthy

  frontend:
    build: ./frontend
    ports:
      - "3000:3000"
    depends_on:
      - backend

volumes:
  postgres-data:
```

```bash
# Build and run all services
docker compose up -d

# Build and run backend manually
cd backend && go build -o server ./cmd/server && ./server

# Build and run frontend manually (uses Bun)
cd frontend && bun install && bun run build && bun run start
```

## CI/CD Pipeline

### GitHub Actions Workflow

See `docs/FULL_REFERENCE.md` lines 1400-1500 for complete workflow.

```yaml
name: Deploy

on:
  push:
    branches: [main]

jobs:
  test-backend:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.25'
      - run: |
          cd backend
          go test ./...
          go vet ./...
  
  test-frontend:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: oven-sh/setup-bun@v1
        with:
          bun-version: latest
      - run: |
          cd frontend
          bun install --frozen-lockfile
          bun test
  
  build-and-deploy:
    needs: [test-backend, test-frontend]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: docker/build-push-action@v4
        with:
          push: true
          tags: ${{ secrets.REGISTRY }}/gatekeeper:${{ github.sha }}
```

## Database Migrations

Schema is managed via embedded raw SQL migrations that run automatically on server startup. Fresh installs execute the bootstrap migration to create all tables; existing databases run incremental migrations. Back up the PostgreSQL database before deploying updates:

```bash
# Using pg_dump for backup
pg_dump -h localhost -U gatekeeper -d gatekeeper > /backups/gatekeeper-$(date +%Y%m%d).sql

# Or using Docker
docker exec postgres pg_dump -U gatekeeper gatekeeper > /backups/gatekeeper-$(date +%Y%m%d).sql
```

## Kubernetes Deployment (Optional)

### PostgreSQL Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gatekeeper-postgres
spec:
  replicas: 1
  selector:
    matchLabels:
      app: gatekeeper-postgres
  template:
    metadata:
      labels:
        app: gatekeeper-postgres
    spec:
      containers:
      - name: postgres
        image: postgres:16-alpine
        ports:
        - containerPort: 5432
        env:
        - name: POSTGRES_DB
          value: gatekeeper
        - name: POSTGRES_USER
          value: gatekeeper
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: gatekeeper-secrets
              key: postgres-password
        volumeMounts:
        - name: postgres-data
          mountPath: /var/lib/postgresql/data
      volumes:
      - name: postgres-data
        persistentVolumeClaim:
          claimName: postgres-pvc
---
apiVersion: v1
kind: Service
metadata:
  name: postgres
spec:
  selector:
    app: gatekeeper-postgres
  ports:
  - protocol: TCP
    port: 5432
    targetPort: 5432
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: postgres-pvc
spec:
  accessModes:
  - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
```

### Backend Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gatekeeper-backend
spec:
  replicas: 3
  selector:
    matchLabels:
      app: gatekeeper-backend
  template:
    metadata:
      labels:
        app: gatekeeper-backend
    spec:
      containers:
      - name: backend
        image: registry.example.com/gatekeeper-backend:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: gatekeeper-secrets
              key: database-url
        - name: CORS_ALLOWED_ORIGINS
          value: "https://app.gatekeeper.example.com"
```

### Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: gatekeeper-backend
spec:
  selector:
    app: gatekeeper-backend
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
```

### Ingress

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: gatekeeper-ingress
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
  - hosts:
    - api.gatekeeper.example.com
    secretName: gatekeeper-tls
  rules:
  - host: api.gatekeeper.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: gatekeeper-backend
            port:
              number: 80
```

## Monitoring

### Health Checks

```bash
# Backend health
curl https://api.gatekeeper.example.com/health

# Frontend health
curl https://app.gatekeeper.example.com/
```

### Metrics Collection

Use Prometheus for metrics:

```go
// Add to main.go
import "github.com/prometheus/client_golang/prometheus/promhttp"

func main() {
    // ... existing setup ...
    
    mux.Handle("/metrics", promhttp.Handler())
}
```

### Logging

Use structured logging:

```go
import "log/slog"

func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)
    
    slog.Info("Server starting", "port", cfg.Port)
}
```

## Security Checklist

- [ ] SSL/TLS certificates configured
- [ ] Environment variables secured (not in code)
- [ ] Database credentials rotated
- [ ] API rate limiting enabled
- [ ] CORS properly configured
- [ ] JWT secret is strong and random
- [ ] Database backups automated
- [ ] Firewall rules configured
- [ ] Security headers set (HSTS, CSP, etc.)
- [ ] Dependencies updated regularly

## Backup Strategy

### Database Backups

```bash
# Daily backup cron job using pg_dump
0 2 * * * docker exec postgres pg_dump -U gatekeeper gatekeeper > /backups/gatekeeper-$(date +\%Y\%m\%d).sql

# Retain 30 days
find /backups -name "gatekeeper-*.sql" -mtime +30 -delete

# Alternative: Use PostgreSQL continuous archiving (WAL)
# Configure in postgresql.conf:
# wal_level = replica
# archive_mode = on
# archive_command = 'cp %p /archive/%f'
```

### Restore from Backup

```bash
# Stop the application
docker compose down backend

# Restore database
docker exec -i postgres psql -U gatekeeper -d gatekeeper < /backups/gatekeeper-20260207.sql

# Or drop and recreate
docker exec postgres dropdb -U gatekeeper gatekeeper
docker exec postgres createdb -U gatekeeper gatekeeper
docker exec -i postgres psql -U gatekeeper -d gatekeeper < /backups/gatekeeper-20260207.sql

# Restart application
docker compose up -d backend
```

## Scaling Considerations

### Horizontal Scaling

- Backend is stateless (JWT-based auth)
- Can run multiple instances behind load balancer
- PostgreSQL supports concurrent connections from multiple backend instances

### Database Scaling

- PostgreSQL natively supports concurrent writes
- Index optimization for common queries (already configured with GIN indexes)
- Consider read replicas for read-heavy workloads
- Use connection pooling (pgBouncer) for high-traffic deployments
- Partition large tables if needed (users, audit logs)

## Troubleshooting

### Common Issues

**Database connection issues:**
```bash
# Check PostgreSQL is running
docker ps | grep postgres

# Test connection
docker exec postgres pg_isready -U gatekeeper

# Check database logs
docker logs postgres

# Verify DATABASE_URL is correct
echo $DATABASE_URL
```

**JWT validation fails:**
```bash
# Check JWT_SECRET is same across instances
# Verify token hasn't expired
# Check clock sync between servers
```

**Sync jobs not running:**
```bash
# Check cron is running
docker logs gatekeeper-backend | grep cron

# Manually trigger sync
curl -X POST https://api.gatekeeper.example.com/api/v1/users/sync \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## Performance Tuning

### Database

```bash
# Analyze queries using EXPLAIN
docker exec -it postgres psql -U gatekeeper -d gatekeeper -c "EXPLAIN ANALYZE SELECT * FROM users WHERE email = 'user@example.com';"

# Update statistics
docker exec postgres psql -U gatekeeper -d gatekeeper -c "ANALYZE;"

# Vacuum database
docker exec postgres psql -U gatekeeper -d gatekeeper -c "VACUUM ANALYZE;"

# Monitor slow queries (add to postgresql.conf)
# log_min_duration_statement = 1000  # Log queries taking > 1s
```

### Go Backend

```bash
# Profile CPU usage
go tool pprof http://localhost:8080/debug/pprof/profile

# Profile memory
go tool pprof http://localhost:8080/debug/pprof/heap
```

## Post-Deployment

1. Verify all services are running
2. Check health endpoints
3. Monitor logs for errors
4. Test critical user flows
5. Verify integrations (Google, Rippling, GitHub)
6. Run smoke tests
7. Monitor performance metrics

## Rollback Plan

If deployment fails:

1. Tag last good version
2. Revert Docker images
3. Restore database from backup if needed
4. Redeploy previous version
5. Verify rollback successful

```bash
# Rollback: restore previous database backup
docker compose down backend

# Restore PostgreSQL backup
docker exec postgres dropdb -U gatekeeper gatekeeper
docker exec postgres createdb -U gatekeeper gatekeeper
docker exec -i postgres psql -U gatekeeper -d gatekeeper < /backups/gatekeeper-YYYYMMDD.sql

# Redeploy previous version
docker compose up -d --force-recreate backend

# Verify rollback
curl https://api.gatekeeper.example.com/health
```
