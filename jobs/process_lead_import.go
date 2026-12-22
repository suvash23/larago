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
	ImportID int64 `json:"import_id"`
}

func (j ProcessLeadImport) Handle(ctx context.Context) error {
	more, err := actions.ProcessLeadImport(ctx, j.ImportID)
	if err == nil {
		if more {
			_, err = queue.Dispatch(ctx, ProcessLeadImport{ImportID: j.ImportID})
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
	now := date.Now(ctx)
	message := err.Error()
	_, updateErr := db.Table("lead_imports").
		WhereEq("id", j.ImportID).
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
