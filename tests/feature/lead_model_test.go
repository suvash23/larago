package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLeadsAllowNullEmailAndWorkspaceScopedDuplicateEmails(t *testing.T) {
	client := tests.New(t)
	firstWorkspace := client.Create(factories.Workspace)
	secondWorkspace := client.Create(factories.Workspace)
	now := date.Now(client.Context())

	insertLead := func(workspaceID int64, email, normalizedEmail any) models.Lead {
		lead, err := db.Table("leads").InsertReturning[models.Lead](client.Context(), db.Values{
			"workspace_id":     workspaceID,
			"first_name":       "Ada",
			"last_name":        "Lovelace",
			"email":            email,
			"normalized_email": normalizedEmail,
			"created_at":       now,
			"updated_at":       now,
		})
		if err != nil {
			t.Fatalf("insert lead: %v", err)
		}

		return lead
	}

	withoutEmail := insertLead(firstWorkspace.ID, nil, nil)
	if withoutEmail.Email != nil || withoutEmail.NormalizedEmail != nil {
		t.Fatal("expected a lead without email to be stored with nullable email fields")
	}
	if withoutEmail.LifecycleStage != models.LeadLifecycleStageNew ||
		withoutEmail.EngagementScore != 0 ||
		withoutEmail.CampaignEligible {
		t.Fatalf("unexpected default lead state: stage=%q score=%d eligible=%t",
			withoutEmail.LifecycleStage, withoutEmail.EngagementScore, withoutEmail.CampaignEligible)
	}

	email := "ada@example.test"
	insertLead(firstWorkspace.ID, email, email)
	insertLead(firstWorkspace.ID, email, email)
	insertLead(secondWorkspace.ID, email, email)

	firstWorkspaceLeads, err := db.Table("leads").
		WhereEq("workspace_id", firstWorkspace.ID).
		WhereEq("normalized_email", email).
		Get[models.Lead](client.Context())
	if err != nil {
		t.Fatalf("query first workspace leads: %v", err)
	}
	if len(firstWorkspaceLeads) != 2 {
		t.Fatalf("first workspace has %d matching leads, want 2", len(firstWorkspaceLeads))
	}

	secondWorkspaceLeads, err := db.Table("leads").
		WhereEq("workspace_id", secondWorkspace.ID).
		WhereEq("normalized_email", email).
		Get[models.Lead](client.Context())
	if err != nil {
		t.Fatalf("query second workspace leads: %v", err)
	}
	if len(secondWorkspaceLeads) != 1 {
		t.Fatalf("second workspace has %d matching leads, want 1", len(secondWorkspaceLeads))
	}
}

func TestLeadConsentAndSuppressionEventsAreIndependentOfLifecycle(t *testing.T) {
	client := tests.New(t)
	workspace := client.Create(factories.Workspace)
	lead := client.Create(factories.Lead.For("workspace", workspace))
	now := date.Now(client.Context())
	ownerID := workspace.OwnerUserID

	consent, err := db.Table("lead_consent_events").InsertReturning[models.LeadConsentEvent](client.Context(), db.Values{
		"workspace_id":       workspace.ID,
		"lead_id":            lead.ID,
		"channel":            models.LeadConsentChannelEmail,
		"action":             models.LeadConsentActionGranted,
		"source":             "import",
		"evidence":           "Consent captured by the source form",
		"occurred_at":        now,
		"created_by_user_id": ownerID,
		"created_at":         now,
	})
	if err != nil {
		t.Fatalf("insert consent event: %v", err)
	}

	suppression, err := db.Table("lead_suppression_events").InsertReturning[models.LeadSuppressionEvent](client.Context(), db.Values{
		"workspace_id":       workspace.ID,
		"lead_id":            lead.ID,
		"channel":            models.LeadConsentChannelEmail,
		"reason":             models.LeadSuppressionReasonUnsubscribe,
		"action":             models.LeadSuppressionActionSuppressed,
		"source":             "user_request",
		"evidence":           "Unsubscribe request received",
		"occurred_at":        now,
		"created_by_user_id": ownerID,
		"created_at":         now,
	})
	if err != nil {
		t.Fatalf("insert suppression event: %v", err)
	}

	consentWithdrawal, err := db.Table("lead_consent_events").InsertReturning[models.LeadConsentEvent](client.Context(), db.Values{
		"workspace_id":       workspace.ID,
		"lead_id":            lead.ID,
		"channel":            models.LeadConsentChannelEmail,
		"action":             models.LeadConsentActionWithdrawn,
		"source":             "unsubscribe",
		"occurred_at":        now,
		"created_by_user_id": ownerID,
		"created_at":         now,
	})
	if err != nil {
		t.Fatalf("insert consent withdrawal: %v", err)
	}

	suppressionRelease, err := db.Table("lead_suppression_events").InsertReturning[models.LeadSuppressionEvent](client.Context(), db.Values{
		"workspace_id":       workspace.ID,
		"lead_id":            lead.ID,
		"channel":            models.LeadConsentChannelEmail,
		"reason":             models.LeadSuppressionReasonUnsubscribe,
		"action":             models.LeadSuppressionActionReleased,
		"source":             "support_review",
		"occurred_at":        now,
		"created_by_user_id": ownerID,
		"created_at":         now,
	})
	if err != nil {
		t.Fatalf("insert suppression release: %v", err)
	}

	storedLead, err := db.Table("leads").Find[models.Lead](client.Context(), lead.ID)
	if err != nil {
		t.Fatalf("reload lead: %v", err)
	}
	if storedLead.LifecycleStage != models.LeadLifecycleStageNew || storedLead.CampaignEligible {
		t.Fatalf("compliance events changed lifecycle or eligibility: stage=%q eligible=%t",
			storedLead.LifecycleStage, storedLead.CampaignEligible)
	}
	if consent.Action != models.LeadConsentActionGranted || consent.Evidence == nil {
		t.Fatalf("consent event was not persisted: %+v", consent)
	}
	if suppression.Action != models.LeadSuppressionActionSuppressed ||
		suppression.Reason != models.LeadSuppressionReasonUnsubscribe ||
		suppression.Evidence == nil {
		t.Fatalf("suppression event was not persisted: %+v", suppression)
	}
	if consentWithdrawal.Action != models.LeadConsentActionWithdrawn ||
		suppressionRelease.Action != models.LeadSuppressionActionReleased {
		t.Fatal("expected consent withdrawal and suppression release events to be persisted")
	}

	client.AssertDatabaseCount("lead_consent_events", 2)
	client.AssertDatabaseCount("lead_suppression_events", 2)
}

func TestLeadCustomFieldValuesUseWorkspaceDefinitions(t *testing.T) {
	client := tests.New(t)
	workspace := client.Create(factories.Workspace)
	lead := client.Create(factories.Lead.For("workspace", workspace))
	now := date.Now(client.Context())

	definition, err := db.Table("custom_field_definitions").InsertReturning[models.CustomFieldDefinition](client.Context(), db.Values{
		"workspace_id": workspace.ID,
		"key":          "company_size",
		"label":        "Company size",
		"field_type":   models.CustomFieldTypeNumber,
		"created_at":   now,
		"updated_at":   now,
	})
	if err != nil {
		t.Fatalf("insert custom field definition: %v", err)
	}

	value, err := db.Table("lead_custom_values").InsertReturning[models.LeadCustomValue](client.Context(), db.Values{
		"workspace_id":               workspace.ID,
		"lead_id":                    lead.ID,
		"custom_field_definition_id": definition.ID,
		"value":                      db.NewJSON[any](42),
		"created_at":                 now,
		"updated_at":                 now,
	})
	if err != nil {
		t.Fatalf("insert custom field value: %v", err)
	}
	if got := fmt.Sprint(value.Value.V); got != "42" {
		t.Fatalf("custom field value = %s, want 42", got)
	}
}

func TestLeadSchemaRejectsInvalidScoreAndCustomFieldType(t *testing.T) {
	t.Run("score", func(t *testing.T) {
		client := tests.New(t)
		workspace := client.Create(factories.Workspace)
		now := date.Now(client.Context())

		err := db.Table("leads").Insert(client.Context(), db.Values{
			"workspace_id":     workspace.ID,
			"first_name":       "Ada",
			"last_name":        "Lovelace",
			"engagement_score": 101,
			"created_at":       now,
			"updated_at":       now,
		})
		if err == nil {
			t.Fatal("expected the database to reject an engagement score above 100")
		}
	})

	t.Run("custom field type", func(t *testing.T) {
		client := tests.New(t)
		workspace := client.Create(factories.Workspace)
		now := date.Now(client.Context())

		err := db.Table("custom_field_definitions").Insert(client.Context(), db.Values{
			"workspace_id": workspace.ID,
			"key":          "unsupported",
			"label":        "Unsupported",
			"field_type":   "currency",
			"created_at":   now,
			"updated_at":   now,
		})
		if err == nil {
			t.Fatal("expected the database to reject an unsupported custom field type")
		}
	})
}
