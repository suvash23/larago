package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addArchivedAtToLeadsTable(ctx context.Context) error {
	return schema.Alter(ctx, "leads", func(table *schema.Blueprint) {
		table.Timestamp("archived_at").Nullable()
		table.Index("workspace_id", "archived_at", "created_at")
	})
}
