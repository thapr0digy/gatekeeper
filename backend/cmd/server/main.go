package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/go-github/v57/github"
	"github.com/yourorg/gatekeeper/internal/database"
	"github.com/yourorg/gatekeeper/internal/handlers"
	ghintegrations "github.com/yourorg/gatekeeper/internal/integrations/github"
	googlews "github.com/yourorg/gatekeeper/internal/integrations/google"
	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/yourorg/gatekeeper/internal/natsconn"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/config"
	"golang.org/x/oauth2"
)

const version = "0.1.0"

func main() {
	// Load configuration
	cfg := config.Load()

	// H-7: Reject empty or short JWT secret
	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 bytes")
	}

	// Connect to database
	db, err := database.NewDatabaseWithConfig(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run SQL migrations for tables that don't exist yet.
	// We use raw SQL instead of GORM AutoMigrate because the DB was created via SQL
	// migrations with UUID types, but GORM models use Go string (maps to text).
	// GORM AutoMigrate tries to ALTER existing UUID columns to text, which fails.
	if err := runPendingMigrations(db); err != nil {
		log.Printf("Warning: Some migrations failed: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	appRepo := repositories.NewApplicationRepository(db)
	requestRepo := repositories.NewAccessRequestRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	auditLogRepo := repositories.NewAuditLogRepository(db)
	refreshTokenRepo := repositories.NewRefreshTokenRepository(db)
	baseAssignmentRepo := repositories.NewBaseAssignmentRepository(db)
	userRoleRepo := repositories.NewUserRoleRepository(db)
	appGroupMappingRepo := repositories.NewApplicationGroupMappingRepository(db)
	terraformResourceRepo := repositories.NewTerraformResourceRepository(db)
	terraformSyncOperationRepo := repositories.NewTerraformSyncOperationRepository(db)

	// Permission repositories
	permissionGroupRepo := repositories.NewPermissionGroupRepository(db)
	userPermissionRepo := repositories.NewUserPermissionRepository(db)
	userPermissionGroupRepo := repositories.NewUserPermissionGroupRepository(db)

	// Workspace repositories (activated for group-based admin access)
	workspaceGroupRepo := repositories.NewWorkspaceGroupRepository(db)
	workspaceGroupMemberRepo := repositories.NewWorkspaceGroupMemberRepository(db)
	workspaceOrgUnitRepo := repositories.NewWorkspaceOrgUnitRepository(db)
	workspaceSyncStatusRepo := repositories.NewWorkspaceSyncStatusRepository(db)
	workspaceConflictRepo := repositories.NewWorkspaceConflictRepository(db)
	workspaceConflictRuleRepo := repositories.NewWorkspaceConflictRuleRepository(db)
	workspaceConflictNotificationRepo := repositories.NewWorkspaceConflictNotificationRepository(db)
	workspaceRollbackSnapshotRepo := repositories.NewWorkspaceRollbackSnapshotRepository(db)
	workspaceRollbackOperationRepo := repositories.NewWorkspaceRollbackOperationRepository(db)
	workspaceRollbackValidationRepo := repositories.NewWorkspaceRollbackValidationRepository(db)
	workspaceRollbackAuditRepo := repositories.NewWorkspaceRollbackAuditRepository(db)
	// Additional workspace repositories (activated for full workspace integration)
	workspaceDeltaStateRepo := repositories.NewWorkspaceDeltaStateRepository(db)
	workspaceDeltaChangeRepo := repositories.NewWorkspaceDeltaChangeRepository(db)
	workspaceDeltaSyncMetricsRepo := repositories.NewWorkspaceDeltaSyncMetricsRepository(db)
	approvalWorkflowRepo := repositories.NewApprovalWorkflowsRepository(db)

	// Initialize Google Workspace client (optional)
	var wsClient *googlews.WorkspaceClient
	if cfg.GoogleServiceAccountFile != "" && cfg.GoogleAdminEmail != "" && cfg.GoogleDomain != "" {
		wc, err := googlews.NewWorkspaceClient(cfg.GoogleServiceAccountFile, cfg.GoogleAdminEmail, cfg.GoogleDomain)
		if err != nil {
			log.Printf("Warning: failed to create Google Workspace client: %v", err)
		} else {
			wsClient = wc
		}
	}

	// Initialize permission service
	permissionService := services.NewPermissionService(
		userPermissionRepo,
		permissionGroupRepo,
		userPermissionGroupRepo,
		userRepo,
	)

	// Seed default data
	seedService := services.NewSeedService(appRepo, roleRepo, userRepo, wsClient, appGroupMappingRepo, cfg.GoogleDomain, cfg.GitHubOrg)
	if err := seedService.SeedDefaults(context.Background()); err != nil {
		log.Fatalf("Failed to seed defaults: %v", err)
	}

	// Seed default permission groups
	if err := permissionService.SeedDefaultPermissionGroups(context.Background()); err != nil {
		log.Printf("Warning: failed to seed permission groups: %v", err)
		log.Printf("Permission groups may need to be created manually")
	}

	// Migrate existing admins to the new permission system
	if err := permissionService.MigrateExistingAdmins(context.Background()); err != nil {
		log.Printf("Warning: failed to migrate existing admins: %v", err)
	}

	// Initialize AI providers
	var primaryAI, fallbackAI services.AIProvider
	if cfg.AIProvider == "openai" {
		primaryAI = services.NewOpenAIProvider(cfg.OpenAIAPIKey, cfg.OpenAIModel)
		fallbackAI = services.NewClaudeProvider(cfg.ClaudeCLIPath)
	} else {
		primaryAI = services.NewClaudeProvider(cfg.ClaudeCLIPath)
		if cfg.OpenAIAPIKey != "" {
			fallbackAI = services.NewOpenAIProvider(cfg.OpenAIAPIKey, cfg.OpenAIModel)
		}
	}

	// Initialize GitHub PR client
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: cfg.GitHubToken})
	ghClient := github.NewClient(oauth2.NewClient(context.Background(), ts))
	githubPR := services.NewGitHubPRClient(ghClient, cfg.GitHubOrg, cfg.GitHubRepo)

	// Initialize Terraform generation service
	tfGenService := services.NewTerraformGenService(appRepo, roleRepo, auditLogRepo, primaryAI, fallbackAI, githubPR, cfg.TerraformDir)

	// Initialize expiration service (wired after accessEventService below)
	var expirationService *services.ExpirationService

	// Initialize terraform sync services
	terraformSyncConfig := &services.TerraformSyncConfig{
		TerraformDir:    cfg.TerraformDir,
		SyncInterval:    cfg.TerraformSyncInterval,
		AutoCreateApps:  cfg.TerraformAutoCreateApps,
		DryRun:          cfg.TerraformSyncDryRun,
		TerraformBinary: cfg.TerraformBinary,
	}

	terraformSyncService := services.NewTerraformSyncService(
		terraformResourceRepo,
		terraformSyncOperationRepo,
		roleRepo,
		appRepo,
		auditLogRepo,
		appGroupMappingRepo,
		terraformSyncConfig,
		nil, // logger - will use default
	)

	terraformSyncWorker := services.NewTerraformSyncWorker(
		terraformSyncService,
		terraformSyncConfig,
		nil, // logger - will use default
	)

	// Initialize log-only group service for Google Workspace provisioning.
	// Group membership changes are logged as pending for IT to fulfill manually.
	logOnlyGroupSvc := services.NewLogOnlyGroupService(auditLogRepo)
	accessEventService := services.NewDirectAccessEventService(userRepo, appGroupMappingRepo, logOnlyGroupSvc, auditLogRepo, userRoleRepo)

	// Now wire expiration service with access event service
	expirationService = services.NewExpirationService(userRoleRepo, auditLogRepo, accessEventService)

	// Wire NATS-based revocation pipeline (optional, controlled by config)
	var jsConn jetstream.JetStream
	var revocationPublisher services.RevocationPublisher
	var revocationConsumer *services.RevocationConsumer
	if cfg.NatsURL != "" {
		nc, err := natsconn.Connect(cfg.NatsURL)
		if err != nil {
			log.Printf("Warning: failed to connect to NATS at %s: %v", cfg.NatsURL, err)
		} else {
			js, err := jetstream.New(nc)
			if err != nil {
				log.Printf("Warning: failed to create JetStream context: %v", err)
				nc.Close()
			} else {
				jsConn = js

				// Wire revocation publisher into expiration service
				publisher := services.NewNatsRevocationPublisher(js)
				revocationPublisher = publisher
				expirationService.SetRevocationPublisher(publisher)

				// Choose group service: real Google API or log-only
				var groupSvc services.TerraformGroupService
				if cfg.GoogleGroupAutoRevoke && wsClient != nil {
					groupSvc = services.NewGoogleAdminGroupService(wsClient.GetAdminService())
					log.Println("Revocation consumer using Google Admin SDK for group removal")
				} else {
					groupSvc = logOnlyGroupSvc
					log.Println("Revocation consumer using log-only group service")
				}

				revocationConsumer = services.NewRevocationConsumer(
					groupSvc,
					appGroupMappingRepo,
					auditLogRepo,
					userRoleRepo,
				)

				if err := revocationConsumer.Start(js); err != nil {
					log.Printf("Warning: failed to start revocation consumer: %v", err)
					revocationConsumer = nil
				}

				// Ensure NATS connection is closed on shutdown
				defer nc.Close()
			}
		}
	}

	// Workspace services (activated for group-based admin access)
	workspaceConflictResolutionService := services.NewWorkspaceConflictResolutionService(
		workspaceConflictRepo,
		workspaceConflictRuleRepo,
		workspaceConflictNotificationRepo,
		workspaceSyncStatusRepo,
		userRepo,
		workspaceGroupRepo,
		workspaceOrgUnitRepo,
	)

	workspaceRollbackService := services.NewWorkspaceRollbackService(
		workspaceRollbackSnapshotRepo,
		workspaceRollbackOperationRepo,
		workspaceRollbackValidationRepo,
		workspaceRollbackAuditRepo,
		auditLogRepo,
		workspaceGroupRepo,
		workspaceGroupMemberRepo,
		workspaceOrgUnitRepo,
		userRepo,
	)

	// Workspace sync service (activated)
	workspaceSyncService := services.NewWorkspaceSyncService(
		wsClient,
		workspaceGroupRepo,
		workspaceGroupMemberRepo,
		workspaceOrgUnitRepo,
		workspaceSyncStatusRepo,
		userRepo,
		workspaceDeltaStateRepo,
		workspaceDeltaChangeRepo,
		workspaceDeltaSyncMetricsRepo,
	)

	// Approval workflows service (activated)
	approvalWorkflowsService := services.NewApprovalWorkflowsService(
		approvalWorkflowRepo,
		requestRepo,
		workspaceGroupRepo,
		workspaceGroupMemberRepo,
		workspaceOrgUnitRepo,
		userRepo,
	)

	// Set up circular dependencies for workspace services
	workspaceRollbackService.SetConflictService(workspaceConflictResolutionService)
	workspaceSyncService.SetRollbackService(workspaceRollbackService)

	// Initialize workspace authorization service for group-based admin access
	var workspaceAuthService *services.WorkspaceAuthorizationService
	var workspacePermissionSyncService *services.WorkspacePermissionSyncService
	if cfg.WorkspaceAdminGroup != "" {
		adminGroupEmail := cfg.WorkspaceAdminGroup
		if !strings.Contains(adminGroupEmail, "@") && cfg.WorkspaceGroupDomain != "" {
			adminGroupEmail = fmt.Sprintf("%s@%s", adminGroupEmail, cfg.WorkspaceGroupDomain)
		}
		workspaceAuthService = services.NewWorkspaceAuthorizationService(
			wsClient,
			workspaceGroupRepo,
			workspaceGroupMemberRepo,
			userRepo,
			adminGroupEmail,
			cfg.WorkspaceGroupDomain,
		)

		// Initialize workspace permission sync service
		workspacePermissionSyncService = services.NewWorkspacePermissionSyncService(
			permissionService,
			workspaceAuthService,
			userRepo,
			permissionGroupRepo,
			roleRepo,
			adminGroupEmail,
		)
	}

	// Initialize admin migration service
	var adminMigrationService *services.AdminMigrationService
	if workspaceAuthService != nil {
		adminMigrationService = services.NewAdminMigrationService(
			userRepo,
			workspaceAuthService,
			cfg.WorkspaceAdminGroup,
		)
	}

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(
		cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL,
		userRepo, roleRepo, refreshTokenRepo, cfg.JWTSecret, cfg.JWTExpiry, cfg.RefreshExpiry,
		cfg.CORSAllowedOrigins, cfg.IsProduction(),
		workspacePermissionSyncService, workspaceAuthService,
	)
	userHandler := handlers.NewUserHandler(userRepo, roleRepo)
	accessRequestHandler := handlers.NewAccessRequestHandler(requestRepo, roleRepo, userRepo, appRepo, auditLogRepo, accessEventService)
	applicationHandler := handlers.NewApplicationHandler(appRepo, userRepo, tfGenService)
	roleHandler := handlers.NewRoleHandler(roleRepo, appRepo, appGroupMappingRepo, userRoleRepo, auditLogRepo, accessEventService)
	baseAssignmentHandler := handlers.NewBaseAssignmentHandler(baseAssignmentRepo, appRepo, userRepo)
	auditLogHandler := handlers.NewAuditLogHandler(auditLogRepo)
	terraformSyncHandler := handlers.NewTerraformSyncHandler(terraformSyncService, terraformSyncWorker, terraformSyncOperationRepo, terraformResourceRepo, cfg.TerraformWebhookSecret, nil)
	groupScriptsHandler := handlers.NewGroupScriptsHandler(appGroupMappingRepo, cfg.GoogleDomain)
	revocationMonitorSvc := services.NewRevocationMonitorService(auditLogRepo, jsConn, revocationPublisher)
	revocationHandler := handlers.NewRevocationHandler(revocationMonitorSvc)

	// Admin migration handler (optional - only if workspace auth service is available)
	var adminMigrationHandler *handlers.AdminMigrationHandler
	if adminMigrationService != nil {
		adminMigrationHandler = handlers.NewAdminMigrationHandler(adminMigrationService)
	}

	// Workspace handlers (activated for group-based admin access)
	workspaceHandler := handlers.NewWorkspaceHandler(
		workspaceGroupRepo,
		workspaceGroupMemberRepo,
		workspaceOrgUnitRepo,
		workspaceSyncStatusRepo,
		workspaceSyncService,
		userRepo,
	)
	workspaceConflictHandler := handlers.NewWorkspaceConflictHandler(
		workspaceConflictRepo,
		workspaceConflictRuleRepo,
		workspaceConflictNotificationRepo,
		workspaceConflictResolutionService,
	)
	workspaceRollbackHandler := handlers.NewWorkspaceRollbackHandler(
		workspaceRollbackService,
		auditLogRepo,
	)
	// Approval workflows handler (activated)
	approvalWorkflowsHandler := handlers.NewApprovalWorkflowsHandler(approvalWorkflowsService)

	// Create router
	mux := http.NewServeMux()

	// Setup middleware
	corsConfig := middleware.DefaultCORSConfig(cfg.CORSAllowedOrigins)
	baseMiddleware := middleware.Chain(
		middleware.RecoverPanic(),
		middleware.RequestID(),
		middleware.Logging(),
		middleware.SecurityHeaders(cfg.IsProduction()),
		middleware.BodyLimit(1<<20), // 1 MB
		middleware.CORS(corsConfig),
	)
	authMiddleware := middleware.Chain(
		baseMiddleware,
		middleware.Auth(cfg.JWTSecret),
	)

	// H-5: Rate limiter for auth endpoints (10 req/s, burst 20)
	authRateLimiter := middleware.NewRateLimiter(10, 20)
	authRateLimited := middleware.Chain(
		baseMiddleware,
		authRateLimiter.Limit(),
	)

	// Public routes
	mux.Handle("GET /health", baseMiddleware.ThenFunc(handlers.Health(version)))

	// Auth routes (rate-limited)
	mux.Handle("GET /api/v1/auth/google", authRateLimited.ThenFunc(authHandler.Login))
	mux.Handle("GET /api/v1/auth/google/login", authRateLimited.ThenFunc(authHandler.Login))
	mux.Handle("GET /api/v1/auth/google/callback", authRateLimited.ThenFunc(authHandler.Callback))
	mux.Handle("POST /api/v1/auth/logout", authMiddleware.ThenFunc(authHandler.Logout))
	mux.Handle("POST /api/v1/auth/refresh", authRateLimited.ThenFunc(authHandler.Refresh))

	// Test auth route (development only) - only register in dev environments
	if cfg.IsDevelopment() {
		mux.Handle("POST /api/v1/auth/test-login", authRateLimited.ThenFunc(authHandler.TestLogin))
	}

	// User routes (protected)
	mux.Handle("GET /api/v1/users/me", authMiddleware.ThenFunc(userHandler.GetCurrentUser))
	mux.Handle("GET /api/v1/users/me/roles", authMiddleware.ThenFunc(userHandler.GetMyRoles))
	mux.Handle("GET /api/v1/users", authMiddleware.ThenFunc(userHandler.ListUsers))
	mux.Handle("GET /api/v1/users/{id}", authMiddleware.ThenFunc(userHandler.GetUser))
	mux.Handle("PATCH /api/v1/users/{id}", authMiddleware.ThenFunc(userHandler.UpdateUser))
	mux.Handle("GET /api/v1/users/{id}/direct-reports", authMiddleware.ThenFunc(userHandler.GetDirectReports))
	mux.Handle("GET /api/v1/users/{id}/roles", authMiddleware.ThenFunc(userHandler.GetUserRoles))

	// Access request routes (protected)
	mux.Handle("POST /api/v1/access-requests", authMiddleware.ThenFunc(accessRequestHandler.Create))
	mux.Handle("GET /api/v1/access-requests", authMiddleware.ThenFunc(accessRequestHandler.List))
	mux.Handle("GET /api/v1/access-requests/me", authMiddleware.ThenFunc(accessRequestHandler.GetMyRequests))
	mux.Handle("GET /api/v1/access-requests/pending-approvals", authMiddleware.ThenFunc(accessRequestHandler.GetPendingApprovals))
	mux.Handle("GET /api/v1/access-requests/{id}", authMiddleware.ThenFunc(accessRequestHandler.GetByID))
	mux.Handle("DELETE /api/v1/access-requests/{id}", authMiddleware.ThenFunc(accessRequestHandler.Cancel))
	mux.Handle("POST /api/v1/access-requests/{id}/review", authMiddleware.ThenFunc(accessRequestHandler.Review))

	// Application routes (protected)
	mux.Handle("GET /api/v1/applications", authMiddleware.ThenFunc(applicationHandler.List))
	mux.Handle("GET /api/v1/applications/{id}", authMiddleware.ThenFunc(applicationHandler.GetByID))

	// Admin application routes (with workspace group support)
	requireAdmin := middleware.RequireAdminWithWorkspace(workspaceAuthService)
	mux.Handle("POST /api/v1/applications", authMiddleware.ThenFunc(requireAdmin(applicationHandler.Create)))
	mux.Handle("PATCH /api/v1/applications/{id}", authMiddleware.ThenFunc(requireAdmin(applicationHandler.Update)))
	mux.Handle("DELETE /api/v1/applications/{id}", authMiddleware.ThenFunc(requireAdmin(applicationHandler.Delete)))
	mux.Handle("POST /api/v1/applications/{id}/generate-terraform", authMiddleware.ThenFunc(requireAdmin(applicationHandler.GenerateTerraform)))

	// Role routes (protected)
	mux.Handle("GET /api/v1/roles", authMiddleware.ThenFunc(roleHandler.List))
	mux.Handle("GET /api/v1/roles/{id}", authMiddleware.ThenFunc(roleHandler.GetByID))

	// Admin role routes
	mux.Handle("POST /api/v1/roles", authMiddleware.ThenFunc(requireAdmin(roleHandler.Create)))
	mux.Handle("PATCH /api/v1/roles/{id}", authMiddleware.ThenFunc(requireAdmin(roleHandler.Update)))
	mux.Handle("GET /api/v1/roles/{id}/group-mapping", authMiddleware.ThenFunc(requireAdmin(roleHandler.GetMapping)))
	mux.Handle("GET /api/v1/applications/{id}/group-mappings", authMiddleware.ThenFunc(requireAdmin(roleHandler.ListMappingsByApplication)))

	// Base assignment routes (admin only)
	mux.Handle("GET /api/v1/admin/base-assignments", authMiddleware.ThenFunc(requireAdmin(baseAssignmentHandler.List)))
	mux.Handle("POST /api/v1/admin/base-assignments", authMiddleware.ThenFunc(requireAdmin(baseAssignmentHandler.Create)))
	mux.Handle("GET /api/v1/admin/base-assignments/{id}", authMiddleware.ThenFunc(requireAdmin(baseAssignmentHandler.GetByID)))
	mux.Handle("PATCH /api/v1/admin/base-assignments/{id}", authMiddleware.ThenFunc(requireAdmin(baseAssignmentHandler.Update)))
	mux.Handle("DELETE /api/v1/admin/base-assignments/{id}", authMiddleware.ThenFunc(requireAdmin(baseAssignmentHandler.Delete)))

	// Application base assignments (protected, read-only)
	mux.Handle("GET /api/v1/applications/{id}/base-assignments", authMiddleware.ThenFunc(baseAssignmentHandler.GetByApplication))

	// Audit log routes
	mux.Handle("GET /api/v1/audit-logs", authMiddleware.ThenFunc(auditLogHandler.List))
	mux.Handle("GET /api/v1/audit-logs/export", authMiddleware.ThenFunc(auditLogHandler.Export))

	// Group scripts routes (admin only)
	mux.Handle("GET /api/v1/admin/group-scripts", authMiddleware.ThenFunc(requireAdmin(groupScriptsHandler.GetScripts)))

	// Integration sync routes (admin only)
	mux.Handle("POST /api/v1/admin/integrations/sync", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.TriggerSync)))
	mux.Handle("GET /api/v1/admin/integrations/sync/status", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.GetSyncStatus)))
	mux.Handle("GET /api/v1/admin/integrations/resources", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.ListResources)))
	mux.Handle("GET /api/v1/admin/integrations/operations", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.ListOperations)))
	mux.Handle("GET /api/v1/admin/integrations/operations/{id}", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.GetOperation)))
	mux.Handle("GET /api/v1/admin/integrations/status", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.GetIntegrationStatus)))

	// Webhook endpoint — authenticated via shared secret, not JWT
	mux.Handle("POST /api/v1/admin/integrations/sync/webhook", baseMiddleware.ThenFunc(terraformSyncHandler.WebhookSync))

	// Revocation monitoring routes (admin only)
	mux.Handle("GET /api/v1/admin/revocations/summary", authMiddleware.ThenFunc(requireAdmin(revocationHandler.GetSummary)))
	mux.Handle("GET /api/v1/admin/revocations/events", authMiddleware.ThenFunc(requireAdmin(revocationHandler.GetEvents)))
	mux.Handle("GET /api/v1/admin/revocations/events/{id}", authMiddleware.ThenFunc(requireAdmin(revocationHandler.GetEvent)))
	mux.Handle("POST /api/v1/admin/revocations/events/{id}/retry", authMiddleware.ThenFunc(requireAdmin(revocationHandler.RetryEvent)))
	mux.Handle("POST /api/v1/admin/revocations/events/{id}/resolve", authMiddleware.ThenFunc(requireAdmin(revocationHandler.ResolveEvent)))

	// Drift detection
	driftEventRepo := repositories.NewDriftEventRepository(db)

	if cfg.DriftScanEnabled && cfg.GitHubToken != "" {
		ghIntegrationClient := ghintegrations.NewClient(&ghintegrations.Config{
			Token: cfg.GitHubToken,
			Org:   cfg.GitHubOrg,
		})

		driftConfig := services.DriftDetectionConfig{
			ScanInterval: cfg.DriftScanInterval,
			GitHubOrg:    cfg.GitHubOrg,
		}
		driftService := services.NewDriftDetectionService(
			driftConfig, driftEventRepo, appGroupMappingRepo,
			workspaceGroupRepo, workspaceGroupMemberRepo,
			auditLogRepo, ghIntegrationClient,
		)
		driftService.Start()
		defer driftService.Stop()

		driftHandler := handlers.NewDriftHandler(
			driftService, driftEventRepo, auditLogRepo,
			ghIntegrationClient, cfg.GitHubOrg,
		)

		mux.Handle("GET /api/v1/admin/drift/summary", authMiddleware.ThenFunc(requireAdmin(driftHandler.GetSummary)))
		mux.Handle("GET /api/v1/admin/drift/events", authMiddleware.ThenFunc(requireAdmin(driftHandler.GetEvents)))
		mux.Handle("POST /api/v1/admin/drift/scan", authMiddleware.ThenFunc(requireAdmin(driftHandler.TriggerScan)))
		mux.Handle("POST /api/v1/admin/drift/{id}/remediate", authMiddleware.ThenFunc(requireAdmin(driftHandler.Remediate)))
	}

	// Workspace sync routes (activated for group-based admin access)

	// Workspace Group Management
	mux.Handle("GET /api/v1/workspace/groups", authMiddleware.ThenFunc(workspaceHandler.ListGroups))
	mux.Handle("GET /api/v1/workspace/groups/{id}", authMiddleware.ThenFunc(workspaceHandler.GetGroup))
	mux.Handle("GET /api/v1/workspace/groups/{id}/members", authMiddleware.ThenFunc(workspaceHandler.GetGroupMembers))

	// Workspace Organizational Units
	mux.Handle("GET /api/v1/workspace/org-units", authMiddleware.ThenFunc(workspaceHandler.ListOrgUnits))
	mux.Handle("GET /api/v1/workspace/org-units/{id}", authMiddleware.ThenFunc(workspaceHandler.GetOrgUnit))

	// User Group Information
	mux.Handle("GET /api/v1/users/{id}/groups", authMiddleware.ThenFunc(workspaceHandler.GetUserGroups))

	// Workspace Sync Operations (admin only)
	mux.Handle("POST /api/v1/workspace/snapshot", authMiddleware.ThenFunc(requireAdmin(workspaceHandler.CreateManualSnapshot)))
	mux.Handle("POST /api/v1/workspace/sync", authMiddleware.ThenFunc(requireAdmin(workspaceHandler.TriggerSync)))
	mux.Handle("GET /api/v1/workspace/sync/status", authMiddleware.ThenFunc(requireAdmin(workspaceHandler.GetSyncStatus)))
	mux.Handle("GET /api/v1/workspace/sync/{id}", authMiddleware.ThenFunc(requireAdmin(workspaceHandler.GetSyncDetail)))

	// Workspace Conflict Management (admin only)
	mux.Handle("GET /api/v1/workspace/conflicts", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.ListConflicts)))
	mux.Handle("GET /api/v1/workspace/conflicts/{id}", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.GetConflict)))
	mux.Handle("GET /api/v1/workspace/conflicts/pending", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.GetPendingConflicts)))
	mux.Handle("GET /api/v1/workspace/conflicts/critical", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.GetCriticalConflicts)))
	mux.Handle("GET /api/v1/workspace/conflicts/escalated", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.GetEscalatedConflicts)))
	mux.Handle("POST /api/v1/workspace/conflicts/detect", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.DetectConflicts)))
	mux.Handle("POST /api/v1/workspace/conflicts/resolve", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.ResolveConflicts)))
	mux.Handle("POST /api/v1/workspace/conflicts/{id}/escalate", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.EscalateConflict)))
	mux.Handle("POST /api/v1/workspace/conflicts/auto-resolve", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.ProcessAutomaticResolution)))
	mux.Handle("POST /api/v1/workspace/conflicts/retry", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.RetryFailedConflicts)))
	mux.Handle("GET /api/v1/workspace/conflicts/analytics", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.GetConflictAnalytics)))

	// Workspace Conflict Rule Management (admin only)
	mux.Handle("GET /api/v1/workspace/conflicts/rules", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.ListConflictRules)))
	mux.Handle("GET /api/v1/workspace/conflicts/rules/{id}", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.GetConflictRule)))
	mux.Handle("POST /api/v1/workspace/conflicts/rules", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.CreateConflictRule)))
	mux.Handle("PUT /api/v1/workspace/conflicts/rules/{id}", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.UpdateConflictRule)))
	mux.Handle("DELETE /api/v1/workspace/conflicts/rules/{id}", authMiddleware.ThenFunc(requireAdmin(workspaceConflictHandler.DeleteConflictRule)))

	// Workspace Conflict Notifications (user-specific)
	mux.Handle("GET /api/v1/workspace/conflicts/notifications", authMiddleware.ThenFunc(workspaceConflictHandler.ListConflictNotifications))
	mux.Handle("PUT /api/v1/workspace/conflicts/notifications/{id}/read", authMiddleware.ThenFunc(workspaceConflictHandler.MarkNotificationAsRead))

	// Workspace Rollback Management (admin only)
	mux.Handle("POST /api/v1/workspace/rollback/snapshots", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.CreateSnapshot)))
	mux.Handle("GET /api/v1/workspace/rollback/snapshots", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.ListSnapshots)))
	mux.Handle("GET /api/v1/workspace/rollback/snapshots/{id}", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.GetSnapshot)))
	mux.Handle("POST /api/v1/workspace/rollback/operations", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.InitiateRollback)))
	mux.Handle("GET /api/v1/workspace/rollback/operations", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.ListRollbackOperations)))
	mux.Handle("GET /api/v1/workspace/rollback/operations/{id}", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.GetRollbackOperation)))
	mux.Handle("POST /api/v1/workspace/rollback/operations/{id}/approve", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.ApproveRollback)))
	mux.Handle("POST /api/v1/workspace/rollback/operations/{id}/execute", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.ExecuteRollback)))
	mux.Handle("POST /api/v1/workspace/rollback/operations/{id}/cancel", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.CancelRollback)))
	mux.Handle("GET /api/v1/workspace/rollback/active", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.GetActiveRollbacks)))
	mux.Handle("GET /api/v1/workspace/rollback/pending-approvals", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.GetPendingApprovals)))
	mux.Handle("GET /api/v1/workspace/rollback/status", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.GetRollbackStatus)))
	mux.Handle("GET /api/v1/workspace/rollback/metrics", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.GetRollbackMetrics)))
	mux.Handle("POST /api/v1/workspace/rollback/cleanup", authMiddleware.ThenFunc(requireAdmin(workspaceRollbackHandler.CleanupExpiredSnapshots)))

	// Approval Workflow Management (admin only)
	mux.Handle("POST /api/v1/approval-workflows", authMiddleware.ThenFunc(requireAdmin(approvalWorkflowsHandler.CreateWorkflow)))
	mux.Handle("GET /api/v1/approval-workflows/{id}", authMiddleware.ThenFunc(approvalWorkflowsHandler.GetWorkflow))
	mux.Handle("PUT /api/v1/approval-workflows/{id}", authMiddleware.ThenFunc(requireAdmin(approvalWorkflowsHandler.UpdateWorkflow)))
	mux.Handle("DELETE /api/v1/approval-workflows/{id}", authMiddleware.ThenFunc(requireAdmin(approvalWorkflowsHandler.DeleteWorkflow)))
	mux.Handle("GET /api/v1/approval-workflows", authMiddleware.ThenFunc(approvalWorkflowsHandler.ListWorkflows))

	// Approval Processing
	mux.Handle("POST /api/v1/approvals/{id}/process", authMiddleware.ThenFunc(approvalWorkflowsHandler.ProcessApproval))
	mux.Handle("GET /api/v1/approvals/pending", authMiddleware.ThenFunc(approvalWorkflowsHandler.GetPendingApprovals))
	mux.Handle("GET /api/v1/access-requests/{id}/approvals", authMiddleware.ThenFunc(approvalWorkflowsHandler.GetRequestApprovals))

	// Delegation Management
	mux.Handle("POST /api/v1/approval-delegations", authMiddleware.ThenFunc(approvalWorkflowsHandler.CreateDelegation))
	mux.Handle("GET /api/v1/approval-delegations/{id}", authMiddleware.ThenFunc(approvalWorkflowsHandler.GetDelegation))
	mux.Handle("GET /api/v1/approval-delegations", authMiddleware.ThenFunc(approvalWorkflowsHandler.ListDelegations))
	mux.Handle("POST /api/v1/approval-delegations/{id}/revoke", authMiddleware.ThenFunc(approvalWorkflowsHandler.RevokeDelegation))
	mux.Handle("GET /api/v1/approval-delegations/me", authMiddleware.ThenFunc(approvalWorkflowsHandler.GetMyDelegations))

	// Approval Analytics (admin only)
	mux.Handle("GET /api/v1/approval-workflows/stats", authMiddleware.ThenFunc(requireAdmin(approvalWorkflowsHandler.GetWorkflowStats)))
	mux.Handle("GET /api/v1/approvals/stats", authMiddleware.ThenFunc(requireAdmin(approvalWorkflowsHandler.GetApprovalStats)))
	mux.Handle("GET /api/v1/approval-workflows/{id}/metrics", authMiddleware.ThenFunc(requireAdmin(approvalWorkflowsHandler.GetWorkflowMetrics)))

	// Admin Migration API (admin only) - only if workspace auth is configured
	if adminMigrationHandler != nil {
		mux.Handle("GET /api/v1/admin/migrate/status", authMiddleware.ThenFunc(requireAdmin(adminMigrationHandler.GetMigrationStatus)))
		mux.Handle("POST /api/v1/admin/migrate/dry-run", authMiddleware.ThenFunc(requireAdmin(adminMigrationHandler.DryRun)))
		mux.Handle("POST /api/v1/admin/migrate/sync-from-groups", authMiddleware.ThenFunc(requireAdmin(adminMigrationHandler.SyncFromGroups)))
	}

	// Start background services
	expirationService.Start()
	defer expirationService.Stop()

	if revocationConsumer != nil {
		defer revocationConsumer.Stop()
	}

	// Start terraform sync worker (background job)
	ctx := context.Background()
	terraformSyncWorker.Start(ctx)
	defer terraformSyncWorker.Stop()

	// Clean up any sync records left in running/pending state from a previous server run.
	workspaceSyncService.CleanupStaleSyncs(ctx)

	// Run initial workspace data sync (groups + memberships) so the DB is
	// populated before any permission checks rely on it.
	if !workspaceSyncService.IsConfigured() {
		log.Println("Skipping initial workspace data sync: Google Workspace integration not configured (GOOGLE_SERVICE_ACCOUNT_FILE, GOOGLE_ADMIN_EMAIL, GOOGLE_DOMAIN)")
	} else {
		go func() {
			log.Println("Running initial workspace data sync (groups + memberships)")
			result, err := workspaceSyncService.PerformFullSync(ctx, &services.SyncOptions{
				SyncType: models.SyncTypeFullSync,
			})
			if err != nil {
				log.Printf("Initial workspace data sync failed: %v", err)
			} else {
				log.Printf("Initial workspace data sync completed: %d groups, %d members, %d org units, %d failed",
					result.GroupsProcessed, result.UsersProcessed, result.OrgUnitsProcessed, result.SyncStatus.FailedRecords)
			}
		}()
	}

	// Start workspace permission sync service (background job)
	if workspacePermissionSyncService != nil {
		workspacePermissionSyncService.Start(ctx)
		defer workspacePermissionSyncService.Stop()
	}

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Starting Gatekeeper server v%s on %s", version, addr)
	log.Printf("Environment: %s", cfg.Env)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}


func notImplemented(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}