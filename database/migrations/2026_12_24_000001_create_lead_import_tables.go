package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeadImportTables(ctx context.Context) error {
	if err := schema.Create(ctx, "leads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("first_name")
		table.String("last_name")
		table.String("email").Nullable()
		table.String("normalized_email").Nullable()
		table.String("phone").Nullable()
		table.String("company").Nullable()
		table.String("job_title").Nullable()
		table.Timestamps()

		table.Index("user_id", "normalized_email", "id")
		table.Index("user_id", "created_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "lead_imports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("status").Default("mapping")
		table.String("file_path")
		table.String("file_name")
		table.BigInteger("file_size")
		table.JSONB("headers").Default("[]")
		table.JSONB("preview_rows").Default("[]")
		table.JSONB("mapping").Default("{}")
		table.String("duplicate_mode").Default("skip")
		table.BigInteger("byte_offset").Default(0)
		table.BigInteger("processed_rows").Default(0)
		table.BigInteger("inserted_count").Default(0)
		table.BigInteger("updated_count").Default(0)
		table.BigInteger("skipped_count").Default(0)
		table.BigInteger("failed_count").Default(0)
		table.Text("error_message").Nullable()
		table.Timestamp("queued_at").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
		table.Index("status", "queued_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "lead_import_errors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("import_id").References("lead_imports").CascadeOnDelete()
		table.BigInteger("row_number")
		table.Text("message")
		table.Unique("import_id", "row_number")
		table.Index("import_id", "id")
	})
}
