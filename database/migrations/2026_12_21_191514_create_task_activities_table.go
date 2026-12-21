package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTaskActivitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "task_activities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("task_id")
		table.String("task_title")
		table.String("action")
		table.Timestamp("created_at")

		table.Index("user_id", "created_at")
		table.Index("task_id")
	})
}
