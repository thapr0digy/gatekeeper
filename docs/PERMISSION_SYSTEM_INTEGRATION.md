# Enhanced Permission System - Integration Guide

## Overview

Phase 2 introduces a sophisticated granular permission system that replaces the simple `IsAdmin` boolean with role-based access control supporting:

- **Granular permissions** for different operations
- **Scoped permissions** (global, application, role, user, workspace)
- **Resource-specific permissions** (e.g., permission for specific application)
- **Permission groups** for easier management
- **Time-based permissions** with expiration
- **Backward compatibility** with existing admin checks

## 1. Enhanced Permission System Integration in main.go

Add the following after the workspace handler initialization:

```go
// Initialize permission repositories
userPermissionRepo := repositories.NewUserPermissionRepository(db)
permissionGroupRepo := repositories.NewPermissionGroupRepository(db)
userPermissionGroupRepo := repositories.NewUserPermissionGroupRepository(db)

// Initialize permission service
permissionService := services.NewPermissionService(
    userPermissionRepo,
    permissionGroupRepo,
    userPermissionGroupRepo,
    userRepo,
)

// Seed default permission groups
if err := permissionService.SeedDefaultPermissionGroups(context.Background()); err != nil {
    log.Printf("Failed to seed permission groups: %v", err)
}

// Migrate existing admin users to new permission system
if err := permissionService.MigrateExistingAdmins(context.Background()); err != nil {
    log.Printf("Failed to migrate existing admins: %v", err)
}

// Initialize permission middleware
permissionMiddleware := middleware.NewPermissionMiddleware(permissionService)
```

## 2. Enhanced Route Registration with Granular Permissions

Replace the workspace routes with permission-specific middleware:

```go
// Workspace routes with granular permissions
if workspaceHandler != nil {
    // View workspace data - requires workspace:view permission
    mux.Handle("GET /api/v1/workspace/groups",
        authMiddleware.ThenFunc(
            permissionMiddleware.RequireGlobalPermission(models.PermissionWorkspaceView)(
                workspaceHandler.ListGroups)))

    mux.Handle("GET /api/v1/workspace/groups/{id}",
        authMiddleware.ThenFunc(
            permissionMiddleware.RequireGlobalPermission(models.PermissionWorkspaceView)(
                workspaceHandler.GetGroup)))

    mux.Handle("GET /api/v1/workspace/groups/{id}/members",
        authMiddleware.ThenFunc(
            permissionMiddleware.RequireGlobalPermission(models.PermissionWorkspaceView)(
                workspaceHandler.GetGroupMembers)))

    // Organizational units - requires org unit view permission
    mux.Handle("GET /api/v1/workspace/org-units",
        authMiddleware.ThenFunc(
            permissionMiddleware.RequireGlobalPermission(models.PermissionWorkspaceOrgUnitView)(
                workspaceHandler.ListOrgUnits)))

    mux.Handle("GET /api/v1/workspace/org-units/{id}",
        authMiddleware.ThenFunc(
            permissionMiddleware.RequireGlobalPermission(models.PermissionWorkspaceOrgUnitView)(
                workspaceHandler.GetOrgUnit)))

    // User groups - requires user view permission
    mux.Handle("GET /api/v1/users/{id}/groups",
        authMiddleware.ThenFunc(
            permissionMiddleware.RequireUserPermission(models.PermissionUserView)(
                workspaceHandler.GetUserGroups)))

    // Workspace sync operations - requires workspace sync permission
    mux.Handle("POST /api/v1/workspace/sync",
        authMiddleware.ThenFunc(
            permissionMiddleware.RequireWorkspaceSync()(
                workspaceHandler.TriggerSync)))

    // Workspace admin operations - requires workspace admin permission
    mux.Handle("GET /api/v1/workspace/sync/status",
        authMiddleware.ThenFunc(
            permissionMiddleware.RequireWorkspaceAdmin()(
                workspaceHandler.GetSyncStatus)))
}
```

## 3. Backward Compatibility with Existing Routes

For existing routes, you can use the compatibility middleware:

```go
// Backward compatible admin routes
mux.Handle("GET /api/v1/admin/users",
    authMiddleware.ThenFunc(
        middleware.RequireAdminCompat(permissionService)(
            adminHandler.ListUsers)))

// Or migrate to new permission system
mux.Handle("PATCH /api/v1/users/{id}",
    authMiddleware.ThenFunc(
        permissionMiddleware.RequireAnyPermission(
            []models.Permission{
                models.PermissionUserEdit,
                models.PermissionUserAdmin,
                models.PermissionSystemAdmin,
            },
            models.ScopeGlobal,
            nil)(userHandler.UpdateUser)))
```

## 4. Database Migration

Run the new permission system migration:

```bash
cd backend
go run cmd/migrate/main.go up
```

This creates:
- `permission_groups` table with default groups
- `user_permissions` table for direct grants
- `user_permission_groups` table for group assignments

## 5. Permission Management Examples

### Grant Direct Permission
```go
// Grant workspace sync permission to a user
err := permissionService.GrantPermission(ctx, userID,
    models.PermissionWorkspaceSync,
    models.ScopeGlobal,
    nil, // no specific resource
    granterID,
    nil) // no expiration
```

### Assign User to Permission Group
```go
// Assign user to Workspace Admin group
err := permissionService.AssignUserToGroup(ctx, userID, groupID,
    models.ScopeGlobal,
    nil, // no specific resource
    granterID)
```

### Check Permission in Handler
```go
func (h *MyHandler) SomeAction(w http.ResponseWriter, r *http.Request) {
    userID, _ := middleware.GetUserID(r.Context())

    // Check if user has permission
    result, err := h.permissionService.HasPermission(ctx, userID,
        models.PermissionApplicationEdit,
        models.ScopeApplication,
        &applicationID)

    if err != nil || !result.HasPermission {
        response.Forbidden(w, "insufficient permissions")
        return
    }

    // Proceed with action...
}
```

## 6. Available Permission Groups

### Standard User
- `user:view`, `application:view`, `role:view`
- `access_request:view`, `workspace:view`

### Application Manager
- All Standard User permissions plus:
- `application:edit`, `application:create`
- `role:edit`, `role:create`, `role:assign`
- `access_request:approve`, `audit:view`

### Workspace Admin
- User and application viewing permissions plus:
- `user:edit`, `workspace:sync`
- `workspace:group:manage`, `workspace:orgunit:view`
- `workspace:admin`, `audit:view`

### System Administrator
- **All permissions** including:
- `system:admin`, `system:config`
- `terraform:admin`, `audit:admin`

## 7. Permission Scope Types

- **Global**: System-wide permission
- **Application**: Permission for specific application
- **Role**: Permission for specific role
- **Group**: Permission for specific workspace group
- **OrgUnit**: Permission for specific organizational unit
- **User**: Permission for specific user

## 8. Migration Strategy

1. **Phase 1**: Deploy with backward compatibility
   - Existing `IsAdmin` checks continue to work
   - New permission system runs in parallel

2. **Phase 2**: Gradual migration
   - Replace `RequireAdmin` with specific permission middleware
   - Test each route with new permissions

3. **Phase 3**: Full migration
   - Remove legacy admin checks
   - All routes use granular permissions

## 9. Testing the New System

```bash
# Check user permissions (requires admin or user:view permission)
curl -H "Authorization: Bearer $JWT_TOKEN" \
  "http://localhost:8080/api/v1/users/me/permissions"

# Trigger workspace sync (requires workspace:sync permission)
curl -X POST -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"sync_type": "full_sync"}' \
  "http://localhost:8080/api/v1/workspace/sync"

# View workspace groups (requires workspace:view permission)
curl -H "Authorization: Bearer $JWT_TOKEN" \
  "http://localhost:8080/api/v1/workspace/groups"
```

## 10. Key Benefits

✅ **Granular Control** - Specific permissions for different operations
✅ **Resource Scoping** - Permissions can be limited to specific resources
✅ **Time-based Access** - Permissions can expire automatically
✅ **Group Management** - Easy assignment via permission groups
✅ **Backward Compatible** - Existing admin system continues to work
✅ **Audit Trail** - Full tracking of who granted permissions when
✅ **Scalable** - Supports complex organizational hierarchies

The enhanced permission system provides enterprise-grade access control while maintaining simplicity for common use cases!