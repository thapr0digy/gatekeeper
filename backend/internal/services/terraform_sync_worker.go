package services

import (
	"context"
	"log/slog"
	"time"
)

// TerraformSyncWorker manages scheduled terraform sync operations.
type TerraformSyncWorker struct {
	syncService *TerraformSyncService
	config      *TerraformSyncConfig
	logger      *slog.Logger
	stopCh      chan struct{}
	doneCh      chan struct{}
	running     bool
}

// NewTerraformSyncWorker creates a new TerraformSyncWorker.
func NewTerraformSyncWorker(
	syncService *TerraformSyncService,
	config *TerraformSyncConfig,
	logger *slog.Logger,
) *TerraformSyncWorker {
	if logger == nil {
		logger = slog.Default()
	}

	return &TerraformSyncWorker{
		syncService: syncService,
		config:      config,
		logger:      logger,
		stopCh:      make(chan struct{}),
		doneCh:      make(chan struct{}),
	}
}

// Start begins the scheduled terraform sync worker.
func (w *TerraformSyncWorker) Start(ctx context.Context) {
	if w.running {
		w.logger.Warn("Terraform sync worker already running")
		return
	}

	w.running = true
	w.logger.Info("Starting terraform sync worker",
		"interval", w.config.SyncInterval,
		"terraform_dir", w.config.TerraformDir,
		"dry_run", w.config.DryRun)

	go w.run(ctx)
}

// Stop gracefully stops the terraform sync worker.
func (w *TerraformSyncWorker) Stop() {
	if !w.running {
		return
	}

	w.logger.Info("Stopping terraform sync worker")
	close(w.stopCh)
	<-w.doneCh
	w.running = false
	w.logger.Info("Terraform sync worker stopped")
}

// IsRunning returns whether the worker is currently running.
func (w *TerraformSyncWorker) IsRunning() bool {
	return w.running
}

// TriggerSync manually triggers a sync operation (non-blocking).
func (w *TerraformSyncWorker) TriggerSync(ctx context.Context) {
	if !w.running {
		w.logger.Warn("Cannot trigger sync: worker not running")
		return
	}

	// Run sync in separate goroutine to avoid blocking
	go func() {
		w.logger.Info("Manual terraform sync triggered")
		if _, err := w.syncService.SyncFromTerraform(ctx); err != nil {
			w.logger.Error("Manual terraform sync failed", "error", err)
		}
	}()
}

// run is the main worker loop.
func (w *TerraformSyncWorker) run(ctx context.Context) {
	defer close(w.doneCh)

	// Run initial sync
	w.logger.Info("Running initial terraform sync")
	if result, err := w.syncService.SyncFromTerraform(ctx); err != nil {
		w.logger.Error("Initial terraform sync failed", "error", err)
	} else {
		w.logger.Info("Initial terraform sync completed",
			"resources_created", result.ResourcesCreated,
			"resources_updated", result.ResourcesUpdated,
			"roles_created", result.RolesCreated,
			"roles_updated", result.RolesUpdated,
			"duration", result.Duration)
	}

	// Set up ticker for scheduled syncs
	ticker := time.NewTicker(w.config.SyncInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Terraform sync worker stopping (context cancelled)")
			return
		case <-w.stopCh:
			w.logger.Info("Terraform sync worker stopping (stop signal)")
			return
		case <-ticker.C:
			w.runScheduledSync(ctx)
		}
	}
}

// runScheduledSync performs a scheduled sync operation.
func (w *TerraformSyncWorker) runScheduledSync(ctx context.Context) {
	w.logger.Debug("Running scheduled terraform sync")

	startTime := time.Now()
	result, err := w.syncService.SyncFromTerraform(ctx)

	if err != nil {
		w.logger.Error("Scheduled terraform sync failed",
			"error", err,
			"duration", time.Since(startTime))
		return
	}

	// Log results
	logLevel := slog.LevelInfo
	if len(result.Errors) > 0 {
		logLevel = slog.LevelWarn
	}

	w.logger.Log(ctx, logLevel, "Scheduled terraform sync completed",
		"duration", result.Duration,
		"resources_created", result.ResourcesCreated,
		"resources_updated", result.ResourcesUpdated,
		"resources_deleted", result.ResourcesDeleted,
		"roles_created", result.RolesCreated,
		"roles_updated", result.RolesUpdated,
		"errors", len(result.Errors))

	// Log any errors
	if len(result.Errors) > 0 {
		for _, errMsg := range result.Errors {
			w.logger.Warn("Terraform sync error", "error", errMsg)
		}
	}

	// Log summary for operations that made changes
	if result.ResourcesCreated > 0 || result.ResourcesUpdated > 0 || result.RolesCreated > 0 || result.RolesUpdated > 0 {
		w.logger.Info("Terraform sync made changes",
			"total_resources", result.ResourcesCreated + result.ResourcesUpdated,
			"total_roles", result.RolesCreated + result.RolesUpdated)
	}
}