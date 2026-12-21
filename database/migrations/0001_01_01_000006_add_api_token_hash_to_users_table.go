package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAPITokenHashToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("api_token_hash").Nullable().Unique()
	})
}
