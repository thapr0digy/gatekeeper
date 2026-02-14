# Database Migrations

This directory contains SQL migration scripts for the Gatekeeper database.

## Running Migrations

### For Development (Docker)

To apply migrations to your local PostgreSQL container:

```bash
# Apply a specific migration
docker exec -i gatekeeper-postgres-1 psql -U gatekeeper -d gatekeeper < backend/migrations/002_add_workspace_user_columns.sql

# Apply all migrations (run from project root)
for migration in backend/migrations/*.sql; do
    echo "Applying migration: $migration"
    docker exec -i gatekeeper-postgres-1 psql -U gatekeeper -d gatekeeper < "$migration"
done
```

### For Production

For production environments, modify the connection details:

```bash
# Using psql directly
psql -h your-host -U your-user -d your-database < backend/migrations/002_add_workspace_user_columns.sql

# Or using environment variables
psql "$DATABASE_URL" < backend/migrations/002_add_workspace_user_columns.sql
```

## Migration Files

- `001_initial_setup.sql` - Initial setup for fresh databases (workspace tables and permission groups)
- `002_add_workspace_user_columns.sql` - Adds Google Workspace integration columns to users table
- `003_add_dual_approval_columns.sql` - Adds dual approval workflow columns to access_requests table
- `004_fix_missing_columns_and_tables.sql` - Adds missing timestamp columns and application_owners table

## Important Notes

- Always backup your database before running migrations in production
- Migrations are designed to be idempotent (safe to run multiple times)
- Test migrations on a copy of production data first
- Run migrations during maintenance windows for production systems

## Creating New Migrations

When adding new migrations:

1. Use sequential numbering: `003_description.sql`, `004_description.sql`, etc.
2. Include descriptive comments
3. Use `IF NOT EXISTS` clauses where appropriate
4. Test on fresh database and existing database
5. Document any special requirements in this README