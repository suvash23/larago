package listeners

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/events"
)

func RecordTaskActivity(ctx context.Context, e events.TaskUpdated) error {
	return db.Table("task_activities").Insert(ctx, db.Values{
		"user_id":    e.UserID,
		"task_id":    e.TaskID,
		"task_title": e.TaskTitle,
		"action":     e.Action,
		"created_at": date.Now(ctx),
	})
}
