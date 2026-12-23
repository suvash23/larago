package leads

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/actions"
	"app/models"
)

type LeadForm struct {
	FirstName        string                    `json:"first_name"`
	LastName         string                    `json:"last_name"`
	Email            *string                   `json:"email"`
	Phone            *string                   `json:"phone"`
	Company          *string                   `json:"company"`
	JobTitle         *string                   `json:"job_title"`
	Source           *string                   `json:"source"`
	LifecycleStage   models.LeadLifecycleStage `json:"lifecycle_stage"`
	CampaignEligible bool                      `json:"campaign_eligible"`
	CustomFields     map[string]string         `json:"custom_fields"`
}

func (f *LeadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(255)),
		rule.Field(&f.LastName, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(255)),
		rule.Field(&f.Company, rule.Max(255)),
		rule.Field(&f.JobTitle, rule.Max(255)),
		rule.Field(&f.Source, rule.Max(255)),
		rule.Field(&f.LifecycleStage, rule.Required, rule.In(
			string(models.LeadLifecycleStageNew),
			string(models.LeadLifecycleStageEngaged),
			string(models.LeadLifecycleStageQualified),
			string(models.LeadLifecycleStageSalesReady),
			string(models.LeadLifecycleStageConverted),
			string(models.LeadLifecycleStageDisqualified),
		)),
	)
}

type LeadFilters struct {
	Search string `json:"q"`
	Page   int    `json:"page"`
}

func (f *LeadFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(255)),
		rule.Field(&f.Page, rule.Min(1)),
	)
}

func (f LeadForm) input() actions.SaveLeadInput {
	return actions.SaveLeadInput{
		FirstName:        f.FirstName,
		LastName:         f.LastName,
		Email:            f.Email,
		Phone:            f.Phone,
		Company:          f.Company,
		JobTitle:         f.JobTitle,
		Source:           f.Source,
		LifecycleStage:   f.LifecycleStage,
		CampaignEligible: f.CampaignEligible,
		CustomFields:     f.CustomFields,
	}
}
