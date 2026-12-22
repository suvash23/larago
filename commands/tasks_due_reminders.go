package commands

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/jobs"
	"app/models"
)

func DispatchTaskDueReminders(ctx context.Context) error {
	dueDate := date.Of(date.Now(ctx).AddDate(0, 0, 1))
	tasks, err := db.Table("tasks").
		WhereEq("due_date", dueDate).
		WhereEq("completed", false).
		WhereNotNull("user_id").
		OrderBy("id").
		Get[models.Task](ctx)
	if err != nil {
		return fmt.Errorf("query tasks due on %s: %w", dueDate, err)
	}

	for _, task := range tasks {
		inserted, err := db.Table("task_reminders").InsertOrIgnore(ctx, db.Values{
			"task_id":    task.ID,
			"due_date":   dueDate,
			"created_at": date.Now(ctx),
		})
		if err != nil {
			return fmt.Errorf("record reminder for task %d: %w", task.ID, err)
		}
		if inserted == 0 {
			continue
		}

		if _, err := queue.Dispatch(ctx, jobs.SendTaskDueReminder{
			TaskID:  task.ID,
			DueDate: dueDate,
		}); err != nil {
			if _, deleteErr := db.Table("task_reminders").
				WhereEq("task_id", task.ID).
				WhereEq("due_date", dueDate).
				Delete(ctx); deleteErr != nil {
				return errors.Join(
					fmt.Errorf("dispatch reminder for task %d: %w", task.ID, err),
					fmt.Errorf("remove reminder guard for task %d: %w", task.ID, deleteErr),
				)
			}

			return fmt.Errorf("dispatch reminder for task %d: %w", task.ID, err)
		}
	}

	return nil
}
