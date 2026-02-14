# Multiple System Owners Design

**Date:** 2026-02-05
**Feature:** Add multiple system owners to applications
**Pattern:** Follow data_sensitivity multi-select implementation

## Overview

Replace single application owner with multiple owners using PostgreSQL native arrays. Any owner can approve access requests (OR logic), providing redundancy without bottlenecks.

## Database Schema Changes

### PostgreSQL Migration
```sql
-- Replace single owner with array
ALTER TABLE applications
DROP COLUMN owner_id,
ADD COLUMN owner_ids text[] DEFAULT '{}';

-- Efficient array indexing
CREATE INDEX idx_applications_owners
ON applications USING GIN (owner_ids);

-- Migrate existing data
UPDATE applications
SET owner_ids = ARRAY[owner_id]
WHERE owner_id IS NOT NULL;
```

### Query Performance
- **Current:** 3 JOINs already (users, roles, applications)
- **New:** Native `'user-id' = ANY(owner_ids)` with GIN index
- **Performance:** Better than SQLite JSON, optimal for PostgreSQL

## Backend Implementation

### Model Updates
```go
type Application struct {
    // Replace single owner
    OwnerIDs []string `json:"owner_ids" gorm:"type:text[]"`
    Owners   []*User  `json:"owners,omitempty" gorm:"many2many:application_owners;..."`

    // Remove deprecated
    // OwnerID *string
    // Owner   *User
}
```

### Approval Logic Updates
```go
// Repository query update
WHERE (
    (users.manager_id = ? AND access_requests.manager_status = ?)
    OR
    (? = ANY(applications.owner_ids) AND access_requests.owner_status = ?)
)

// Access request validation
func (ar *AccessRequest) IsOwnerOf(userID string) bool {
    for _, ownerID := range ar.Role.Application.OwnerIDs {
        if ownerID == userID {
            return true
        }
    }
    return false
}
```

### Validation
- At least one owner required
- All owner IDs must exist in users table
- Migration data integrity checks

## Frontend Implementation

### Type Updates
```typescript
export interface Application {
    owner_ids: string[];
    owners?: User[];
    // Remove: owner_id, owner
}
```

### Multi-Select UI (following data_sensitivity pattern)
- Dropdown to select from available users
- Selected owners shown as removable tags
- Same styling and interaction as data sensitivity field
- Real-time validation feedback

### Component Logic
```tsx
const [ownerIds, setOwnerIds] = useState<string[]>([]);

const toggleOwner = (userId: string) => {
  setOwnerIds(prev =>
    prev.includes(userId)
      ? prev.filter(id => id !== userId)
      : [...prev, userId]
  );
};
```

## Approval Workflow

### OR Logic Implementation
- **Any owner can approve** - satisfies owner approval requirement
- **No deadlocks** - single approval unblocks request
- **Redundancy** - multiple owners provide backup coverage
- **Backward compatible** - existing single-owner apps work the same

### Query Updates
```sql
-- Approval check becomes
SELECT * FROM access_requests ar
JOIN applications a ON a.id = ar.role.application_id
WHERE 'current-user-id' = ANY(a.owner_ids)
AND ar.owner_status = 'pending'
```

## Migration Strategy

### PostgreSQL Setup
1. Add PostgreSQL container to development environment
2. Update connection strings and drivers
3. Run schema migration scripts
4. Verify data integrity

### Rollback Plan
- Keep migration scripts reversible
- Backup existing SQLite data
- Test migration on copy first

### Testing
- Unit tests: `IsOwnerOf()` with multiple owners
- Integration tests: Approval queries with `ANY()` operator
- E2E tests: Multi-select UI functionality
- Performance tests: Array queries vs JOIN performance

## Benefits

- **Performance:** Native PostgreSQL array operations with GIN indexing
- **Scalability:** Future-ready for additional PostgreSQL features
- **Usability:** Familiar multi-select pattern from data sensitivity
- **Reliability:** Multiple approvers prevent single points of failure
- **Maintainability:** Consistent with existing code patterns

## Implementation Priority

1. PostgreSQL migration and schema updates
2. Backend model and repository changes
3. Frontend type and UI updates
4. Testing and validation
5. Documentation updates

## Success Criteria

- [ ] Multiple owners can be assigned to applications
- [ ] Any owner can approve access requests
- [ ] UI follows data_sensitivity multi-select pattern
- [ ] PostgreSQL queries perform better than SQLite baseline
- [ ] Zero data loss during migration
- [ ] All existing functionality preserved