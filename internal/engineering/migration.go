package engineering

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// BackfillOptions controls the backfill behaviour.
type BackfillOptions struct {
	DryRun    bool
	BatchSize int // default 500
}

// BackfillReport contains the result of the backfill run.
type BackfillReport struct {
	TotalScanned             int
	Migrated                 int
	SkippedAlreadyMigrated   int
	SkippedNoWorkflowStatus  int
	Errors                   int
	ErrorDetails             []TaskError
}

// TaskError records a per-task failure.
type TaskError struct {
	TaskID string
	Error  string
}

// BackfillSubtaskTemplate defines the initial state for a subtask to be created.
type BackfillSubtaskTemplate struct {
	SubtaskType   string
	Title         string
	Status        string
	SortOrder     int
	BlockedReason string // empty unless status is BLOCKED
}

// workflowStatusToSubtasks maps legacy metadata.workflowStatus to subtask sets.
var workflowStatusToSubtasks = map[string][]BackfillSubtaskTemplate{
	store.WorkflowStatusDraft: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusDraft, 1),
	},
	store.WorkflowStatusWaitingPMAnalysis: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusInProgress, 1),
	},
	store.WorkflowStatusReadyForEngineering: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusReady, 2),
	},
	store.WorkflowStatusPMReview: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusReady, 2),
	},
	store.WorkflowStatusArchitecturePlanning: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusInProgress, 2),
	},
	store.WorkflowStatusArchitectureReady: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusReady, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusReady, 4),
	},
	store.WorkflowStatusCodingPlanReady: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusReady, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusReady, 4),
	},
	store.WorkflowStatusInDev: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusInProgress, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusInProgress, 4),
	},
	store.WorkflowStatusInReview: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusCompleted, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusCompleted, 4),
		backfillTemplate(SubtaskTypeReview, SubtaskStatusInProgress, 5),
	},
	store.WorkflowStatusReadyToMerge: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusCompleted, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusCompleted, 4),
		backfillTemplate(SubtaskTypeReview, SubtaskStatusCompleted, 5),
		backfillTemplate(SubtaskTypeQA, SubtaskStatusReady, 6),
	},
	store.WorkflowStatusMerged: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusCompleted, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusCompleted, 4),
		backfillTemplate(SubtaskTypeReview, SubtaskStatusCompleted, 5),
		backfillTemplate(SubtaskTypeQA, SubtaskStatusInProgress, 6),
	},
	store.WorkflowStatusDeployed: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusCompleted, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusCompleted, 4),
		backfillTemplate(SubtaskTypeReview, SubtaskStatusCompleted, 5),
		backfillTemplate(SubtaskTypeQA, SubtaskStatusCompleted, 6),
		backfillTemplate(SubtaskTypeDeploy, SubtaskStatusInProgress, 7),
	},
	store.WorkflowStatusCompleted: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusCompleted, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusCompleted, 4),
		backfillTemplate(SubtaskTypeReview, SubtaskStatusCompleted, 5),
		backfillTemplate(SubtaskTypeQA, SubtaskStatusCompleted, 6),
		backfillTemplate(SubtaskTypeDeploy, SubtaskStatusCompleted, 7),
	},
	store.WorkflowStatusCancelled: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCancelled, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCancelled, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusCancelled, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusCancelled, 4),
		backfillTemplate(SubtaskTypeReview, SubtaskStatusCancelled, 5),
		backfillTemplate(SubtaskTypeQA, SubtaskStatusCancelled, 6),
		backfillTemplate(SubtaskTypeDeploy, SubtaskStatusCancelled, 7),
	},
	store.WorkflowStatusBlockedRequirement: {
		backfillTemplateBlocked(SubtaskTypePMAnalysis, SubtaskStatusBlocked, 1, "requirement_blocked"),
	},
	store.WorkflowStatusBlockedTechnical: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplateBlocked(SubtaskTypeBackendImplementation, SubtaskStatusBlocked, 3, "technical_blocked"),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusInProgress, 4),
	},
	store.WorkflowStatusBlockedDependency: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplateBlocked(SubtaskTypeBackendImplementation, SubtaskStatusBlocked, 3, "dependency_blocked"),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusInProgress, 4),
	},
	store.WorkflowStatusBlockedReview: {
		backfillTemplate(SubtaskTypePMAnalysis, SubtaskStatusCompleted, 1),
		backfillTemplate(SubtaskTypeArchitecture, SubtaskStatusCompleted, 2),
		backfillTemplate(SubtaskTypeBackendImplementation, SubtaskStatusCompleted, 3),
		backfillTemplate(SubtaskTypeFrontendImplementation, SubtaskStatusCompleted, 4),
		backfillTemplateBlocked(SubtaskTypeReview, SubtaskStatusBlocked, 5, "review_blocked"),
	},
}

// scannedTask is a lightweight row from the team_tasks scan.
type scannedTask struct {
	ID       uuid.UUID
	TenantID uuid.UUID
	TeamID   uuid.UUID
	Metadata map[string]any
}

// BackfillFromWorkflowStatus performs the workflow-status backfill.
func BackfillFromWorkflowStatus(ctx context.Context, db *sql.DB, opts BackfillOptions) (BackfillReport, error) {
	if opts.BatchSize <= 0 {
		opts.BatchSize = 500
	}

	var report BackfillReport
	for offset := 0; ; {
		tasks, err := scanTasksBatch(ctx, db, opts.BatchSize, offset)
		if err != nil {
			return report, fmt.Errorf("scan batch: %w", err)
		}
		if len(tasks) == 0 {
			break
		}

		for _, task := range tasks {
			report.TotalScanned++
			delta, err := processBackfillTask(ctx, db, task, opts, taskAlreadyMigrated, migrateTask)
			report.Migrated += delta.Migrated
			report.SkippedAlreadyMigrated += delta.SkippedAlreadyMigrated
			report.SkippedNoWorkflowStatus += delta.SkippedNoWorkflowStatus
			if err != nil {
				report.Errors++
				report.ErrorDetails = append(report.ErrorDetails, TaskError{TaskID: task.ID.String(), Error: err.Error()})
				slog.Warn("backfill: task failed", "task_id", task.ID, "error", err)
			}
		}

		offset += len(tasks)
		if len(tasks) < opts.BatchSize {
			break
		}
	}

	return report, nil
}

// processBackfillTask applies the migration rules for one task.
func processBackfillTask(
	ctx context.Context,
	db *sql.DB,
	task scannedTask,
	opts BackfillOptions,
	alreadyMigrated func(context.Context, *sql.DB, uuid.UUID) (bool, error),
	migrate func(context.Context, *sql.DB, scannedTask, []BackfillSubtaskTemplate) error,
) (BackfillReport, error) {
	var report BackfillReport
	workflowStatus, _ := task.Metadata["workflowStatus"].(string)
	if workflowStatus == "" {
		report.SkippedNoWorkflowStatus++
		return report, nil
	}

	migrated, err := alreadyMigrated(ctx, db, task.ID)
	if err != nil {
		return report, fmt.Errorf("check idempotency: %w", err)
	}
	if migrated {
		report.SkippedAlreadyMigrated++
		slog.Info("backfill: skipped already migrated", "task_id", task.ID, "workflowStatus", workflowStatus)
		return report, nil
	}

	templates, ok := workflowStatusToSubtasks[workflowStatus]
	if !ok {
		report.SkippedNoWorkflowStatus++
		slog.Info("backfill: skipped unknown workflowStatus", "task_id", task.ID, "workflowStatus", workflowStatus)
		return report, nil
	}

	if opts.DryRun {
		slog.Info("backfill dry-run: would migrate", "task_id", task.ID, "workflowStatus", workflowStatus, "subtask_count", len(templates))
		report.Migrated++
		return report, nil
	}

	if err := migrate(ctx, db, task, templates); err != nil {
		return report, fmt.Errorf("migrate task: %w", err)
	}

	report.Migrated++
	slog.Info("backfill: migrated", "task_id", task.ID, "workflowStatus", workflowStatus, "subtask_count", len(templates))
	return report, nil
}

// scanTasksBatch fetches a batch of team_tasks with a non-null workflowStatus.
func scanTasksBatch(ctx context.Context, db *sql.DB, limit, offset int) ([]scannedTask, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, tenant_id, team_id, metadata
		FROM team_tasks
		WHERE metadata->>'workflowStatus' IS NOT NULL
		ORDER BY id
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []scannedTask
	for rows.Next() {
		var task scannedTask
		var metaRaw []byte
		if err := rows.Scan(&task.ID, &task.TenantID, &task.TeamID, &metaRaw); err != nil {
			return nil, err
		}
		if len(metaRaw) > 0 {
			if err := json.Unmarshal(metaRaw, &task.Metadata); err != nil {
				return nil, fmt.Errorf("decode task metadata: %w", err)
			}
		}
		if task.Metadata == nil {
			task.Metadata = make(map[string]any)
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

// taskAlreadyMigrated returns true when a task already has engineering subtasks
// or has the migration marker on metadata.
func taskAlreadyMigrated(ctx context.Context, db *sql.DB, taskID uuid.UUID) (bool, error) {
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM engineering_subtask WHERE parent_task_id = $1`, taskID).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	var migrated bool
	if err := db.QueryRowContext(ctx, `
		SELECT COALESCE((metadata->>'engineeringWorkflowMigrated') = 'true', false)
		FROM team_tasks
		WHERE id = $1`, taskID).Scan(&migrated); err != nil {
		return false, err
	}
	return migrated, nil
}

// migrateTask creates engineering subtasks and marks the parent task migrated.
func migrateTask(ctx context.Context, db *sql.DB, task scannedTask, templates []BackfillSubtaskTemplate) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	now := time.Now().UTC()
	for _, tmpl := range templates {
		subtaskID := uuid.Must(uuid.NewV7())
		var blockedReason any
		if tmpl.BlockedReason != "" {
			blockedReason = tmpl.BlockedReason
		}

		if _, err = tx.ExecContext(ctx, `
			INSERT INTO engineering_subtask
				(id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
				 status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
				 started_at, completed_at, created_at, updated_at, created_by, updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)`,
			subtaskID, task.ID, task.TenantID, task.TeamID, tmpl.SubtaskType, tmpl.Title, nil,
			tmpl.Status, nil, tmpl.SortOrder, nil, blockedReason, []byte(`{}`), nil, nil, now, now, nil, nil,
		); err != nil {
			return fmt.Errorf("insert subtask %s: %w", tmpl.SubtaskType, err)
		}

		histID := uuid.Must(uuid.NewV7())
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO engineering_subtask_status_history
				(id, subtask_id, parent_task_id, from_status, to_status, reason,
				 changed_by, changed_by_type, changed_at, metadata)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			histID, subtaskID, task.ID, nil, tmpl.Status, nullIfEmpty(tmpl.BlockedReason), nil, ChangedBySystemAggregator, now, []byte(`{}`),
		); err != nil {
			return fmt.Errorf("insert history for %s: %w", tmpl.SubtaskType, err)
		}
	}

	if _, err = tx.ExecContext(ctx, `
		UPDATE team_tasks
		SET metadata = COALESCE(metadata, '{}'::jsonb) || '{"engineeringWorkflowMigrated": true}'::jsonb
		WHERE id = $1`, task.ID); err != nil {
		return fmt.Errorf("set migration marker: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func backfillTemplate(subtaskType, status string, sortOrder int) BackfillSubtaskTemplate {
	return BackfillSubtaskTemplate{
		SubtaskType: subtaskType,
		Title:       subtaskTitle(subtaskType),
		Status:      status,
		SortOrder:   sortOrder,
	}
}

func backfillTemplateBlocked(subtaskType, status string, sortOrder int, blockedReason string) BackfillSubtaskTemplate {
	t := backfillTemplate(subtaskType, status, sortOrder)
	t.BlockedReason = blockedReason
	return t
}

func nullIfEmpty(v string) any {
	if v == "" {
		return nil
	}
	return v
}

// subtaskTitle returns a human-readable title for a subtask type.
func subtaskTitle(subtaskType string) string {
	titles := map[string]string{
		SubtaskTypePMAnalysis:             "PM Analysis",
		SubtaskTypePlanning:               "Planning",
		SubtaskTypeArchitecture:           "Architecture",
		SubtaskTypeBackendImplementation:  "Backend Implementation",
		SubtaskTypeFrontendImplementation: "Frontend Implementation",
		SubtaskTypeImplementation:         "Implementation",
		SubtaskTypeReview:                 "Review",
		SubtaskTypeCodeReview:             "Code Review",
		SubtaskTypeQA:                     "QA",
		SubtaskTypeQATesting:              "QA Testing",
		SubtaskTypeDeploy:                 "Deploy",
		SubtaskTypeCustom:                 "Custom",
	}
	if t, ok := titles[subtaskType]; ok {
		return t
	}
	return subtaskType
}
