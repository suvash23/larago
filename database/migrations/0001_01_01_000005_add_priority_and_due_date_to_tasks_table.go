package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPriorityAndDueDateToTasksTable(ctx context.Context) error {
	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.String("priority").Default("medium")
		table.Date("due_date").Nullable()
	})
}
