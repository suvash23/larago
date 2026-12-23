package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestLeadsCanBeCreatedUpdatedAndValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Get("/leads/create").
		AssertOK().
		AssertInertia("Leads/Create")

	client.ActingAs(&user).
		From("/leads/create").
		Post("/leads", url.Values{
			"first_name":        {"Ada"},
			"last_name":         {"Lovelace"},
			"email":             {"Ada@Example.Test"},
			"company":           {"Analytical Engines"},
			"lifecycle_stage":   {"new"},
			"campaign_eligible": {"true"},
		}).
		AssertRedirectContains("/leads/")

	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	lead, err := db.Table("leads").
		WhereEq("workspace_id", workspaceID).
		WhereEq("normalized_email", "ada@example.test").
		First[models.Lead](client.Context())
	if err != nil {
		t.Fatalf("find created lead: %v", err)
	}
	if lead.FirstName != "Ada" || !lead.CampaignEligible {
		t.Fatalf("created lead = %+v", lead)
	}

	client.ActingAs(&user).
		Put(fmt.Sprintf("/leads/%d", lead.ID), url.Values{
			"first_name":      {"Augusta"},
			"last_name":       {"Lovelace"},
			"email":           {"ada@example.test"},
			"company":         {"Analytical Engines"},
			"lifecycle_stage": {"qualified"},
		}).
		AssertRedirect(fmt.Sprintf("/leads/%d", lead.ID))

	updated, err := db.Table("leads").Find[models.Lead](client.Context(), lead.ID)
	if err != nil {
		t.Fatalf("find updated lead: %v", err)
	}
	if updated.FirstName != "Augusta" || updated.LifecycleStage != models.LeadLifecycleStageQualified ||
		updated.CampaignEligible {
		t.Fatalf("updated lead fields = %+v", updated)
	}

	client.ActingAs(&user).
		From("/leads/create").
		Post("/leads", url.Values{
			"first_name":      {"Grace"},
			"last_name":       {"Hopper"},
			"email":           {" ADA@example.test "},
			"lifecycle_stage": {"new"},
		}).
		AssertRedirectBackWithErrors("email")

	client.ActingAs(&user).
		From("/leads/create").
		Post("/leads", url.Values{
			"first_name":      {"Grace"},
			"last_name":       {"Hopper"},
			"lifecycle_stage": {"unknown"},
		}).
		AssertRedirectBackWithErrors("lifecycle_stage")
}

func TestLeadListSearchArchiveAndWorkspaceIsolation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	ownerWorkspaceID, err := models.WorkspaceIDForUser(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	otherWorkspaceID, err := models.WorkspaceIDForUser(client.Context(), other.ID)
	if err != nil {
		t.Fatal(err)
	}
	ownerWorkspace, err := db.Table("workspaces").Find[models.Workspace](client.Context(), ownerWorkspaceID)
	if err != nil {
		t.Fatal(err)
	}
	otherWorkspace, err := db.Table("workspaces").Find[models.Workspace](client.Context(), otherWorkspaceID)
	if err != nil {
		t.Fatal(err)
	}

	ada := client.Create(factories.Lead.For("workspace", ownerWorkspace))
	ada.FirstName = "Ada"
	ada.LastName = "Lovelace"
	ada.Company = new("Engine Company")
	if _, err := db.Table("leads").WhereEq("id", ada.ID).Update(client.Context(), db.Values{
		"first_name": "Ada",
		"last_name":  "Lovelace",
		"company":    "Engine Company",
	}); err != nil {
		t.Fatal(err)
	}
	foreignLead := client.Create(factories.Lead.For("workspace", otherWorkspace))

	client.Get("/leads").AssertRedirect("/login")
	client.ActingAs(&owner).
		Get("/leads?q=Engine").
		AssertOK().
		AssertInertia("Leads/Index").
		AssertProp("total", int64(1)).
		AssertProp("leads.0.first_name", "Ada")

	client.ActingAs(&owner).
		Get(fmt.Sprintf("/leads/%d", foreignLead.ID)).
		AssertNotFound()
	client.ActingAs(&owner).
		Post(fmt.Sprintf("/leads/%d/archive", foreignLead.ID), nil).
		AssertNotFound()

	client.ActingAs(&owner).
		Post(fmt.Sprintf("/leads/%d/archive", ada.ID), nil).
		AssertRedirect("/leads")

	client.ActingAs(&owner).
		Get("/leads").
		AssertOK().
		AssertInertia("Leads/Index").
		AssertProp("total", int64(0))
	client.ActingAs(&owner).Get(fmt.Sprintf("/leads/%d", ada.ID)).AssertNotFound()

	archived, err := db.Table("leads").Find[models.Lead](client.Context(), ada.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil {
		t.Fatal("expected the lead to be soft archived")
	}
}

func TestLeadCustomFieldsAndImportsIgnoreArchivedDuplicates(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	definition, err := db.Table("custom_field_definitions").InsertReturning[models.CustomFieldDefinition](client.Context(), db.Values{
		"workspace_id": workspaceID,
		"key":          "employee_count",
		"label":        "Employee count",
		"field_type":   models.CustomFieldTypeNumber,
		"created_at":   now,
		"updated_at":   now,
	})
	if err != nil {
		t.Fatal(err)
	}

	lead, err := actions.CreateLead(client.Context(), workspaceID, user.ID, actions.SaveLeadInput{
		FirstName:      "Ada",
		LastName:       "Lovelace",
		Email:          new("ada@example.test"),
		LifecycleStage: models.LeadLifecycleStageNew,
		CustomFields:   map[string]string{"employee_count": "42"},
	})
	if err != nil {
		t.Fatalf("create lead with custom value: %v", err)
	}
	value, err := db.Table("lead_custom_values").
		WhereEq("lead_id", lead.ID).
		WhereEq("custom_field_definition_id", definition.ID).
		First[models.LeadCustomValue](client.Context())
	if err != nil {
		t.Fatalf("load lead custom value: %v", err)
	}
	if value.Value.V != float64(42) {
		t.Fatalf("numeric custom field value = %v, want 42", value.Value.V)
	}
	client.ActingAs(&user).
		Get(fmt.Sprintf("/leads/%d/edit", lead.ID)).
		AssertOK().
		AssertInertia("Leads/Edit").
		AssertProp("customFields.0.label", "Employee count").
		AssertProp("customFields.0.value", "42")

	_, err = actions.UpdateLead(client.Context(), workspaceID, lead.ID, actions.SaveLeadInput{
		FirstName:      "Ada",
		LastName:       "Lovelace",
		Email:          new("ada@example.test"),
		LifecycleStage: models.LeadLifecycleStageNew,
		CustomFields:   map[string]string{"employee_count": "not-a-number"},
	})
	var inputError *actions.LeadInputError
	if !errors.As(err, &inputError) || inputError.Field != "custom_fields.employee_count" {
		t.Fatalf("invalid custom field error = %v", err)
	}

	if archived, err := actions.ArchiveLead(client.Context(), workspaceID, lead.ID); err != nil || !archived {
		t.Fatalf("archive lead: archived=%t err=%v", archived, err)
	}

	importRecord := createLeadImport(t, client, user, "first_name,last_name,email\nGrace,Hopper,ada@example.test\n",
		map[string]int{"first_name": 0, "last_name": 1, "email": 2}, models.LeadImportDuplicateSkip)
	client.Attempt(jobs.ProcessLeadImport{ImportID: importRecord.ID, WorkspaceID: workspaceID}).AssertSucceeded()

	activeLeads, err := db.Table("leads").
		WhereEq("workspace_id", workspaceID).
		WhereEq("normalized_email", "ada@example.test").
		WhereNull("archived_at").
		Get[models.Lead](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(activeLeads) != 1 || activeLeads[0].FirstName != "Grace" {
		t.Fatalf("active leads after importing over archived duplicate = %+v", activeLeads)
	}
}
