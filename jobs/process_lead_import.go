package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type ProcessLeadImport struct {
	ImportID    int64 `json:"import_id"`
	WorkspaceID int64 `json:"workspace_id"`
}

func (j ProcessLeadImport) Handle(ctx context.Context) error {
	workspaceID, exists, err := resolveWorkspaceID(ctx, j.ImportID, j.WorkspaceID)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	j.WorkspaceID = workspaceID

	more, err := actions.ProcessLeadImport(ctx, j.ImportID, j.WorkspaceID)
	if err == nil {
		if more {
			_, err = queue.Dispatch(ctx, ProcessLeadImport{
				ImportID:    j.ImportID,
				WorkspaceID: j.WorkspaceID,
			})
			if err != nil {
				return fmt.Errorf("dispatch continuation for lead import %d: %w", j.ImportID, err)
			}
		}

		return nil
	}
	if errors.Is(err, actions.ErrInvalidLeadCSV) {
		return queue.Fail(err)
	}

	return err
}

func (j ProcessLeadImport) JobOptions() queue.Options {
	return queue.Options{
		Queue:     "imports",
		Backoff:   []time.Duration{10 * time.Second, time.Minute},
		Timeout:   15 * time.Minute,
		RetryFor:  24 * time.Hour,
		MaxErrors: 5,
	}
}

func (j ProcessLeadImport) Failed(ctx context.Context, err error) error {
	workspaceID, exists, resolveErr := resolveWorkspaceID(ctx, j.ImportID, j.WorkspaceID)
	if resolveErr != nil {
		return resolveErr
	}
	if !exists {
		return nil
	}
	j.WorkspaceID = workspaceID

	now := date.Now(ctx)
	message := err.Error()
	_, updateErr := db.Table("lead_imports").
		WhereEq("id", j.ImportID).
		WhereEq("workspace_id", j.WorkspaceID).
		WhereIn("status", []string{models.LeadImportStatusQueued, models.LeadImportStatusProcessing}).
		Update(ctx, db.Values{
			"status":        models.LeadImportStatusFailed,
			"error_message": message,
			"finished_at":   now,
			"updated_at":    now,
		})
	if updateErr != nil {
		return fmt.Errorf("mark lead import %d as failed: %w", j.ImportID, updateErr)
	}

	return nil
}

func resolveWorkspaceID(ctx context.Context, importID, workspaceID int64) (int64, bool, error) {
	if workspaceID < 0 {
		return 0, false, fmt.Errorf("lead import %d has an invalid workspace ID", importID)
	}
	if workspaceID > 0 {
		return workspaceID, true, nil
	}

	imports, err := db.Table("lead_imports").
		WhereEq("id", importID).
		Limit(1).
		Get[models.LeadImport](ctx)
	if err != nil {
		return 0, false, fmt.Errorf("resolve workspace for lead import %d: %w", importID, err)
	}
	if len(imports) == 0 {
		return 0, false, nil
	}
	if imports[0].WorkspaceID <= 0 {
		return 0, false, fmt.Errorf("lead import %d has no workspace", importID)
	}

	return imports[0].WorkspaceID, true, nil
}
