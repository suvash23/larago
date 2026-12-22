package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"

	"app/models"
)

func addLeadIntelligenceFields(ctx context.Context) error {
	return schema.Alter(ctx, "leads", func(table *schema.Blueprint) {
		table.String("source").Nullable()
		table.String("lifecycle_stage").Default(string(models.LeadLifecycleStageNew))
		table.BigInteger("engagement_score").Default(0)
		table.Boolean("campaign_eligible").Default(false)
		table.Index("workspace_id", "source")
		table.Index("workspace_id", "lifecycle_stage", "engagement_score")
		table.Index("workspace_id", "campaign_eligible")
		table.Check("leads_lifecycle_stage_check", fmt.Sprintf(
			"lifecycle_stage IN ('%s', '%s', '%s', '%s', '%s', '%s')",
			models.LeadLifecycleStageNew,
			models.LeadLifecycleStageEngaged,
			models.LeadLifecycleStageQualified,
			models.LeadLifecycleStageSalesReady,
			models.LeadLifecycleStageConverted,
			models.LeadLifecycleStageDisqualified,
		))
		table.Check("leads_engagement_score_check", "engagement_score >= 0 AND engagement_score <= 100")
	})
}
