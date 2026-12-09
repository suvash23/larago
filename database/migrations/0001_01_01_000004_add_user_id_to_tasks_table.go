package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUserIDToTasksTable(ctx context.Context) error {
	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
	})
}
