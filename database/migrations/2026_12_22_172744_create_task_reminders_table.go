package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTaskRemindersTable(ctx context.Context) error {
	return schema.Create(ctx, "task_reminders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("task_id").Constrained().CascadeOnDelete()
		table.Date("due_date")
		table.Timestamp("created_at")

		table.Unique("task_id", "due_date")
	})
}
