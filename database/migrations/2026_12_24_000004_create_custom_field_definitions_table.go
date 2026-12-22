package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"

	"app/models"
)

func createCustomFieldDefinitionsTable(ctx context.Context) error {
	return schema.Create(ctx, "custom_field_definitions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("key")
		table.String("label")
		table.String("field_type")
		table.Timestamps()
		table.Unique("workspace_id", "key")
		table.Index("workspace_id", "field_type")
		table.Check("custom_field_definitions_field_type_check", fmt.Sprintf(
			"field_type IN ('%s', '%s', '%s', '%s')",
			models.CustomFieldTypeText,
			models.CustomFieldTypeNumber,
			models.CustomFieldTypeDate,
			models.CustomFieldTypeBoolean,
		))
	})
}
