package models

import (
	"time"
)

type LeadLifecycleStage string

const (
	LeadLifecycleStageNew          LeadLifecycleStage = "new"
	LeadLifecycleStageEngaged      LeadLifecycleStage = "engaged"
	LeadLifecycleStageQualified    LeadLifecycleStage = "qualified"
	LeadLifecycleStageSalesReady   LeadLifecycleStage = "sales_ready"
	LeadLifecycleStageConverted    LeadLifecycleStage = "converted"
	LeadLifecycleStageDisqualified LeadLifecycleStage = "disqualified"
)

type Lead struct {
	ID               int64              `json:"id"`
	WorkspaceID      int64              `json:"workspace_id"`
	UserID           *int64             `json:"user_id"`
	FirstName        string             `json:"first_name"`
	LastName         string             `json:"last_name"`
	Email            *string            `json:"email"`
	NormalizedEmail  *string            `json:"normalized_email"`
	Phone            *string            `json:"phone"`
	Company          *string            `json:"company"`
	JobTitle         *string            `json:"job_title"`
	Source           *string            `json:"source"`
	LifecycleStage   LeadLifecycleStage `json:"lifecycle_stage" db:",default"`
	EngagementScore  int64              `json:"engagement_score" db:",default"`
	CampaignEligible bool               `json:"campaign_eligible" db:",default"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`

	User              *User                  `json:"user,omitzero" model:"belongs_to"`
	Workspace         *Workspace             `json:"workspace,omitzero" model:"belongs_to"`
	CustomValues      []LeadCustomValue      `json:"custom_values,omitzero" model:"has_many"`
	ConsentEvents     []LeadConsentEvent     `json:"consent_events,omitzero" model:"has_many"`
	SuppressionEvents []LeadSuppressionEvent `json:"suppression_events,omitzero" model:"has_many"`
}
