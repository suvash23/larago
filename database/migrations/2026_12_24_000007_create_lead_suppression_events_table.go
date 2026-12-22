package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/models"
)

func createLeadSuppressionEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "lead_suppression_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("lead_id").References("leads").CascadeOnDelete()
		table.String("channel")
		table.String("reason")
		table.String("action")
		table.String("source").Nullable()
		table.Text("evidence").Nullable()
		table.Timestamp("occurred_at").Default(db.Raw("CURRENT_TIMESTAMP"))
		table.ForeignID("created_by_user_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at").Default(db.Raw("CURRENT_TIMESTAMP"))
		table.Index("workspace_id", "lead_id", "channel", "reason", "occurred_at", "id")
		table.Check("lead_suppression_events_action_check", fmt.Sprintf(
			"action IN ('%s', '%s')",
			models.LeadSuppressionActionSuppressed,
			models.LeadSuppressionActionReleased,
		))
	})
}
