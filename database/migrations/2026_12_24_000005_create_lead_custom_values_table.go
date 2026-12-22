package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeadCustomValuesTable(ctx context.Context) error {
	return schema.Create(ctx, "lead_custom_values", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("lead_id").References("leads").CascadeOnDelete()
		table.ForeignID("custom_field_definition_id").References("custom_field_definitions").CascadeOnDelete()
		table.JSONB("value")
		table.Timestamps()
		table.Unique("workspace_id", "lead_id", "custom_field_definition_id")
		table.Index("workspace_id", "custom_field_definition_id")
	})
}
