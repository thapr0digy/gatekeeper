# Gatekeeper Documentation

## Quick Reference

- **[FULL_REFERENCE.md](FULL_REFERENCE.md)** - Complete technical specification (all details)
- **[architecture.md](architecture.md)** - System design and architecture patterns
- **[CHANGES.md](CHANGES.md)** - What changed from original requirements

## How to Use These Docs

The main CLAUDE.md in the root is lightweight. When you need detailed information:

1. **Starting out?** Read `architecture.md` first
2. **Need database details?** See `FULL_REFERENCE.md` lines 73-181
3. **API endpoints?** See `FULL_REFERENCE.md` lines 232-345  
4. **Integrations?** See `FULL_REFERENCE.md` lines 346-700 and 1800-1950
5. **Deployment?** See `FULL_REFERENCE.md` lines 1200-1450
6. **Development steps?** See `FULL_REFERENCE.md` lines 1550-1750

## With Claude Code

Instead of loading the massive FULL_REFERENCE.md, reference specific sections:

```
"Read docs/architecture.md and explain the backend structure"

"Extract the database schema from docs/database-schema.md and show
the multiple owners implementation"

"Look at the API documentation in docs/api-endpoints.md and explain
the multiple owners endpoints"

"Review the PostgreSQL array implementation for multiple system owners"
```

This keeps token usage low while giving Claude Code access to all details!

## Recent Features

### ✅ Multiple System Owners (Completed)
Applications now support multiple owners using PostgreSQL arrays for distributed ownership:

- **Database**: PostgreSQL `text[]` arrays with GIN indexes for efficient queries
- **API**: `owner_ids` array replaces single `owner_id` field
- **Frontend**: Multi-select dropdown for choosing multiple owners
- **Performance**: Optimized queries with `? = ANY(owner_ids)` syntax
- **Constraints**: At least one owner required per application

**Benefits:**
- Distributed responsibility and reduced single points of failure
- Shared ownership for critical systems
- Better coverage for access approvals across time zones
- Maintains audit trails and approval workflows
