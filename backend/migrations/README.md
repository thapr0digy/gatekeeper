# Database Migrations

This directory contains embedded SQL migration scripts for the Gatekeeper database. All `.sql` files are compiled into the Go binary via `embed.FS` (see `embed.go`) and executed automatically on server startup.

## How It Works

### Fresh Install (New Database)
When the server starts against an empty database, it runs `000000_bootstrap.up.sql` which creates all 39 tables, indexes, constraints, triggers, and seed data in a single transaction. No manual steps needed.

### Existing Database
When the server starts against a database that already has tables, it runs incremental migrations (`000008` through `000013`) and patches any missing schema from earlier migrations via `ensureFoundationSchema()`.

### Migration Logic
All migration logic lives in `backend/cmd/server/migrations.go`:
- `runPendingMigrations()` — entry point, detects fresh vs existing DB
- `isDatabaseFresh()` — checks if `users` table exists
- `runBootstrap()` — reads and executes `000000_bootstrap.up.sql` via `migrations.FS`
- `runIncrementalMigrations()` — runs numbered migrations for existing DBs
- `ensureFoundationSchema()` — idempotently adds any missing columns/tables

## Migration Files

- `000000_bootstrap.up.sql` — Consolidated bootstrap: creates all tables for fresh installs
- `000001_initial_schema.up.sql` through `000012_*.up.sql` — Historical incremental migrations (run selectively for existing databases)
- `embed.go` — Go embed directive that compiles all `.sql` files into the binary

## Important Notes

- **No manual SQL execution needed** — migrations run automatically on `go run ./cmd/server`
- **GORM is query-only** — schema is managed entirely via raw SQL to preserve UUID column types
- **Migrations are embedded** — SQL files are compiled into the binary via Go's `embed.FS`, no filesystem access needed at runtime
- **Idempotent** — all migrations use `IF NOT EXISTS` and `ADD COLUMN IF NOT EXISTS` clauses
- Always backup your database before deploying updates in production

## Adding New Migrations

1. Create a new `.sql` file with the next number: `000014_description.up.sql`
2. Add the migration to the `pending` slice in `backend/cmd/server/migrations.go`
3. Also add the changes to `000000_bootstrap.up.sql` so fresh installs get the complete schema
4. Test on both fresh and existing databases
5. Use `IF NOT EXISTS` clauses for idempotency
