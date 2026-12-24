package feature_test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestLeadImportUploadMapsAndQueuesForOwner(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	owner := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	definition := createLeadCustomFieldDefinition(t, client, workspaceID, "employee_count", "Employee count", models.CustomFieldTypeNumber)
	unmappedDefinition := createLeadCustomFieldDefinition(t, client, workspaceID, "tier", "Tier", models.CustomFieldTypeText)

	response := client.ActingAs(&owner).Upload("/lead-imports", nil, webtest.File{
		Field:   "file",
		Name:    "leads.csv",
		Content: []byte("first_name,last_name,email,source,employee_count\nAda,Lovelace,ada@example.com,referral,12\n"),
	})
	importRecord, err := db.Table("lead_imports").
		WhereEq("user_id", owner.ID).
		First[models.LeadImport](client.Context())
	if err != nil {
		t.Fatalf("expected uploaded import: %v", err)
	}
	response.AssertRedirect(fmt.Sprintf("/lead-imports/%d/mapping", importRecord.ID))

	client.ActingAs(&owner).
		Get(fmt.Sprintf("/lead-imports/%d/mapping", importRecord.ID)).
		AssertOK().
		AssertInertia("LeadImports/Mapping").
		AssertProp("import.file_name", "leads.csv").
		AssertProp("suggestedMapping.first_name", 0).
		AssertProp("suggestedMapping.last_name", 1).
		AssertProp("suggestedMapping.source", 3).
		AssertProp("customFields.0.label", "Employee count").
		AssertProp("customFields.1.label", "Tier")

	client.ActingAs(&owner).
		From(fmt.Sprintf("/lead-imports/%d/mapping", importRecord.ID)).
		Post(fmt.Sprintf("/lead-imports/%d/start", importRecord.ID), url.Values{
			"first_name_column": {"0"},
			"last_name_column":  {"1"},
			"email_column":      {"2"},
			"source_column":     {"3"},
			"custom_field_columns[" + strconv.FormatInt(definition.ID, 10) + "]":         {"4"},
			"custom_field_columns[" + strconv.FormatInt(unmappedDefinition.ID, 10) + "]": {""},
			"duplicate_mode": {"skip"},
		}).
		AssertRedirect(fmt.Sprintf("/lead-imports/%d", importRecord.ID))

	queuedImport, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if queuedImport.Mapping.V["source"] != 3 ||
		queuedImport.Mapping.V[actions.LeadImportCustomFieldMappingKey(definition.ID)] != 4 {
		t.Fatalf("stored mapping = %#v", queuedImport.Mapping.V)
	}
	if _, mapped := queuedImport.Mapping.V[actions.LeadImportCustomFieldMappingKey(unmappedDefinition.ID)]; mapped {
		t.Fatal("an unmapped custom field was persisted")
	}

	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessLeadImport]) bool {
		return job.Job.ImportID == importRecord.ID &&
			job.Job.WorkspaceID == importRecord.WorkspaceID
	})

	other := client.Create(factories.User)
	client.ActingAs(&other).
		Get(fmt.Sprintf("/lead-imports/%d", importRecord.ID)).
		AssertNotFound()
	client.ActingAs(&other).
		Post(fmt.Sprintf("/lead-imports/%d/start", importRecord.ID), url.Values{}).
		AssertNotFound()
}

func TestLeadImportDuplicatePoliciesAndRowErrors(t *testing.T) {
	testsByMode := []struct {
		mode          string
		wantInserted  int64
		wantUpdated   int64
		wantSkipped   int64
		wantFailed    int64
		wantLeadCount int
		wantFirstName string
	}{
		{mode: models.LeadImportDuplicateSkip, wantInserted: 2, wantSkipped: 1, wantFailed: 1, wantLeadCount: 2, wantFirstName: "Ada"},
		{mode: models.LeadImportDuplicateUpdate, wantInserted: 2, wantUpdated: 1, wantFailed: 1, wantLeadCount: 2, wantFirstName: "Grace"},
		{mode: models.LeadImportDuplicateAllow, wantInserted: 3, wantFailed: 1, wantLeadCount: 3, wantFirstName: "Ada"},
	}
	content := "first_name,last_name,email,phone\n" +
		"Ada,Lovelace,Ada@Example.com,111\n" +
		"Grace,Hopper,ada@example.com,222\n" +
		"Alan,Turing,,333\n" +
		",No Name,bad@example.com,444\n"

	for _, test := range testsByMode {
		t.Run(test.mode, func(t *testing.T) {
			client := tests.New(t, laraveltest.FakeDisk("local"))
			user := client.Create(factories.User)
			importRecord := createLeadImport(t, client, user, content, map[string]int{
				"first_name": 0,
				"last_name":  1,
				"email":      2,
				"phone":      3,
			}, test.mode)

			client.Attempt(jobs.ProcessLeadImport{
				ImportID:    importRecord.ID,
				WorkspaceID: importRecord.WorkspaceID,
			}).AssertSucceeded()

			updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
			if err != nil {
				t.Fatal(err)
			}
			if updated.Status != models.LeadImportStatusCompleted ||
				updated.InsertedCount != test.wantInserted ||
				updated.UpdatedCount != test.wantUpdated ||
				updated.SkippedCount != test.wantSkipped ||
				updated.FailedCount != test.wantFailed ||
				updated.ProcessedRows != 4 {
				t.Fatalf("import summary = status %q, processed %d, inserted %d, updated %d, skipped %d, failed %d",
					updated.Status, updated.ProcessedRows, updated.InsertedCount, updated.UpdatedCount, updated.SkippedCount, updated.FailedCount)
			}

			leads, err := db.Table("leads").WhereEq("user_id", user.ID).OrderBy("id").Get[models.Lead](client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if len(leads) != test.wantLeadCount {
				t.Fatalf("got %d leads, want %d", len(leads), test.wantLeadCount)
			}
			if leads[0].FirstName != test.wantFirstName {
				t.Errorf("first lead name = %q, want %q", leads[0].FirstName, test.wantFirstName)
			}
			if updated.FailedCount != 0 {
				if _, err := db.Table("lead_import_errors").
					WhereEq("import_id", importRecord.ID).
					First[models.LeadImportError](client.Context()); err != nil {
					t.Fatalf("expected a stored row error: %v", err)
				}
			}
		})
	}
}

func TestLeadImportPersistsTypedCustomFieldsAndSource(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	definitions := []models.CustomFieldDefinition{
		createLeadCustomFieldDefinition(t, client, workspaceID, "segment", "Segment", models.CustomFieldTypeText),
		createLeadCustomFieldDefinition(t, client, workspaceID, "employee_count", "Employee count", models.CustomFieldTypeNumber),
		createLeadCustomFieldDefinition(t, client, workspaceID, "joined_on", "Joined on", models.CustomFieldTypeDate),
		createLeadCustomFieldDefinition(t, client, workspaceID, "verified", "Verified", models.CustomFieldTypeBoolean),
	}
	content := "first_name,last_name,email,source,segment,employee_count,joined_on,verified\n" +
		"Ada,Lovelace,Ada@Example.test,referral,Mid-market,42.5,2026-03-10,true\n" +
		"Grace,Hopper,Grace@Example.test,conference,Enterprise,100,2025-01-02,false\n"
	mapping := map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
		"source":     3,
	}
	for i, definition := range definitions {
		mapping[actions.LeadImportCustomFieldMappingKey(definition.ID)] = i + 4
	}
	importRecord := createLeadImport(t, client, user, content, mapping, models.LeadImportDuplicateSkip)

	client.Attempt(jobs.ProcessLeadImport{
		ImportID:    importRecord.ID,
		WorkspaceID: workspaceID,
	}).AssertSucceeded()

	lead, err := db.Table("leads").
		WhereEq("workspace_id", workspaceID).
		WhereEq("normalized_email", "ada@example.test").
		First[models.Lead](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if lead.Source == nil || *lead.Source != "referral" {
		t.Fatalf("lead source = %v, want referral", lead.Source)
	}
	if lead.CampaignEligible {
		t.Fatal("CSV import must not enable campaign eligibility")
	}

	values, err := db.Table("lead_custom_values").
		WhereEq("workspace_id", workspaceID).
		WhereEq("lead_id", lead.ID).
		Get[models.LeadCustomValue](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[int64]any, len(values))
	for _, value := range values {
		got[value.CustomFieldDefinitionID] = value.Value.V
	}
	if got[definitions[0].ID] != "Mid-market" ||
		got[definitions[1].ID] != float64(42.5) ||
		got[definitions[2].ID] != "2026-03-10" ||
		got[definitions[3].ID] != true {
		t.Fatalf("stored custom values = %#v", got)
	}

	secondLead, err := db.Table("leads").
		WhereEq("workspace_id", workspaceID).
		WhereEq("normalized_email", "grace@example.test").
		First[models.Lead](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	assertLeadCustomValue(t, client, secondLead.ID, definitions[0].ID, "Enterprise")
	assertLeadCustomValue(t, client, secondLead.ID, definitions[1].ID, float64(100))
	assertLeadCustomValue(t, client, secondLead.ID, definitions[2].ID, "2025-01-02")
	assertLeadCustomValue(t, client, secondLead.ID, definitions[3].ID, false)
}

func TestLeadImportAllowDuplicatesKeepsCustomValuesWithEachLead(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	segment := createLeadCustomFieldDefinition(t, client, workspaceID, "segment", "Segment", models.CustomFieldTypeText)
	content := "first_name,last_name,email,segment\n" +
		"Ada,Lovelace,same@example.test,First\n" +
		"Grace,Hopper,SAME@example.test,Second\n" +
		"NoEmail,Person,,Third\n"
	importRecord := createLeadImport(t, client, user, content, map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
		actions.LeadImportCustomFieldMappingKey(segment.ID): 3,
	}, models.LeadImportDuplicateAllow)

	client.Attempt(jobs.ProcessLeadImport{ImportID: importRecord.ID, WorkspaceID: workspaceID}).AssertSucceeded()

	duplicates, err := db.Table("leads").
		WhereEq("workspace_id", workspaceID).
		WhereEq("normalized_email", "same@example.test").
		OrderBy("id").
		Get[models.Lead](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(duplicates) != 2 {
		t.Fatalf("got %d duplicate email leads, want 2", len(duplicates))
	}
	assertLeadCustomValue(t, client, duplicates[0].ID, segment.ID, "First")
	assertLeadCustomValue(t, client, duplicates[1].ID, segment.ID, "Second")

	noEmailLead, err := db.Table("leads").
		WhereEq("workspace_id", workspaceID).
		WhereEq("first_name", "NoEmail").
		First[models.Lead](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	assertLeadCustomValue(t, client, noEmailLead.ID, segment.ID, "Third")
}

func TestLeadImportUpdatesMappedCustomFieldsAndPreservesSkippedValues(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	employeeCount := createLeadCustomFieldDefinition(t, client, workspaceID, "employee_count", "Employee count", models.CustomFieldTypeNumber)
	tier := createLeadCustomFieldDefinition(t, client, workspaceID, "tier", "Tier", models.CustomFieldTypeText)
	region := createLeadCustomFieldDefinition(t, client, workspaceID, "region", "Region", models.CustomFieldTypeText)
	lead, err := actions.CreateLead(client.Context(), workspaceID, user.ID, actions.SaveLeadInput{
		FirstName:      "Ada",
		LastName:       "Lovelace",
		Email:          new("ada@example.test"),
		LifecycleStage: models.LeadLifecycleStageNew,
		CustomFields: map[string]string{
			"employee_count": "10",
			"tier":           "Old",
			"region":         "North",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	content := "first_name,last_name,email,source,employee_count,tier\nGrace,Hopper,ada@example.test,conference,42,\n"
	mapping := map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
		"source":     3,
		actions.LeadImportCustomFieldMappingKey(employeeCount.ID): 4,
		actions.LeadImportCustomFieldMappingKey(tier.ID):          5,
	}
	importRecord := createLeadImport(t, client, user, content, mapping, models.LeadImportDuplicateUpdate)
	client.Attempt(jobs.ProcessLeadImport{ImportID: importRecord.ID, WorkspaceID: workspaceID}).AssertSucceeded()

	updatedLead, err := db.Table("leads").Find[models.Lead](client.Context(), lead.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedLead.FirstName != "Grace" || updatedLead.Source == nil || *updatedLead.Source != "conference" {
		t.Fatalf("updated lead = %#v", updatedLead)
	}

	assertLeadCustomValue(t, client, lead.ID, employeeCount.ID, float64(42))
	assertLeadCustomValueMissing(t, client, lead.ID, tier.ID)
	assertLeadCustomValue(t, client, lead.ID, region.ID, "North")

	skippedImport := createLeadImport(t, client, user, content, mapping, models.LeadImportDuplicateSkip)
	client.Attempt(jobs.ProcessLeadImport{ImportID: skippedImport.ID, WorkspaceID: workspaceID}).AssertSucceeded()
	assertLeadCustomValue(t, client, lead.ID, employeeCount.ID, float64(42))
	assertLeadCustomValueMissing(t, client, lead.ID, tier.ID)
}

func TestLeadImportInvalidCustomValuesBecomeRowErrors(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	definition := createLeadCustomFieldDefinition(t, client, workspaceID, "employee_count", "Employee count", models.CustomFieldTypeNumber)
	content := "first_name,last_name,email,employee_count\n" +
		"Bad,Value,bad@example.test,not-a-number\n" +
		"Good,Value,good@example.test,12\n"
	importRecord := createLeadImport(t, client, user, content, map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
		actions.LeadImportCustomFieldMappingKey(definition.ID): 3,
	}, models.LeadImportDuplicateSkip)

	client.Attempt(jobs.ProcessLeadImport{ImportID: importRecord.ID, WorkspaceID: workspaceID}).AssertSucceeded()

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusCompleted || updated.InsertedCount != 1 || updated.FailedCount != 1 {
		t.Fatalf("import summary = status %q, inserted %d, failed %d",
			updated.Status, updated.InsertedCount, updated.FailedCount)
	}
	rowError, err := db.Table("lead_import_errors").
		WhereEq("import_id", importRecord.ID).
		First[models.LeadImportError](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if rowError.RowNumber != 2 || !strings.Contains(rowError.Message, "valid number") {
		t.Fatalf("row error = %#v", rowError)
	}

	show := client.ActingAs(&user).
		Get(fmt.Sprintf("/lead-imports/%d", importRecord.ID)).
		AssertOK().
		AssertInertia("LeadImports/Show").
		AssertProp("import.processed_rows", 2).
		AssertProp("import.failed_count", 1).
		AssertProp("errors.0.row_number", 2)
	timings := show.Prop[map[string]int64]("timings")
	if len(timings) != 3 {
		t.Fatalf("timing props = %#v", timings)
	}
	client.ActingAs(&user).
		Get(fmt.Sprintf("/lead-imports/%d/errors.csv", importRecord.ID)).
		AssertOK().
		AssertSee("row_number").
		AssertSee("Enter a valid number")

	otherUser := client.Create(factories.User)
	client.ActingAs(&otherUser).
		Get(fmt.Sprintf("/lead-imports/%d/errors.csv", importRecord.ID)).
		AssertNotFound()
}

func TestLeadImportMappingRejectsCustomFieldsFromAnotherWorkspace(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	owner := client.Create(factories.User)
	otherUser := client.Create(factories.User)
	otherWorkspaceID, err := models.WorkspaceIDForUser(client.Context(), otherUser.ID)
	if err != nil {
		t.Fatal(err)
	}
	foreignDefinition := createLeadCustomFieldDefinition(
		t,
		client,
		otherWorkspaceID,
		"foreign_field",
		"Foreign field",
		models.CustomFieldTypeText,
	)
	response := client.ActingAs(&owner).Upload("/lead-imports", nil, webtest.File{
		Field:   "file",
		Name:    "leads.csv",
		Content: []byte("first_name,last_name,foreign_field\nAda,Lovelace,value\n"),
	})
	importRecord, err := db.Table("lead_imports").
		WhereEq("user_id", owner.ID).
		First[models.LeadImport](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirect(fmt.Sprintf("/lead-imports/%d/mapping", importRecord.ID))

	client.ActingAs(&owner).
		From(fmt.Sprintf("/lead-imports/%d/mapping", importRecord.ID)).
		Post(fmt.Sprintf("/lead-imports/%d/start", importRecord.ID), url.Values{
			"first_name_column": {"0"},
			"last_name_column":  {"1"},
			"custom_field_columns[" + strconv.FormatInt(foreignDefinition.ID, 10) + "]": {"2"},
			"duplicate_mode": {"skip"},
		}).
		AssertRedirectBackWithErrors("custom_field_columns")
}

func TestLeadImportProcessesAcrossChunks(t *testing.T) {
	const rowCount = 4_000
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)

	var data strings.Builder
	data.WriteString("first_name,last_name,email\n")
	for i := 0; i < rowCount; i++ {
		fmt.Fprintf(&data, "Lead,%d,lead%d@example.test\n", i, i)
	}

	importRecord := createLeadImport(t, client, user, data.String(), map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
	}, models.LeadImportDuplicateSkip)
	client.Attempt(jobs.ProcessLeadImport{
		ImportID:    importRecord.ID,
		WorkspaceID: importRecord.WorkspaceID,
	}).AssertSucceeded()

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusCompleted ||
		updated.ProcessedRows != rowCount ||
		updated.InsertedCount != rowCount ||
		updated.FailedCount != 0 {
		t.Fatalf("batch summary = status %q, processed %d, inserted %d, failed %d",
			updated.Status, updated.ProcessedRows, updated.InsertedCount, updated.FailedCount)
	}
}

func TestLeadImportLimitsWorkPerAttempt(t *testing.T) {
	const rowCount = 20_001
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)

	var data strings.Builder
	data.WriteString("first_name,last_name,email\n")
	for i := 0; i < rowCount; i++ {
		fmt.Fprintf(&data, "Lead,%d,lead%d@example.test\n", i, i)
	}

	importRecord := createLeadImport(t, client, user, data.String(), map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
	}, models.LeadImportDuplicateAllow)
	more, err := actions.ProcessLeadImport(client.Context(), importRecord.ID, importRecord.WorkspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if !more {
		t.Fatal("expected the import to need another job attempt")
	}

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusProcessing || updated.ProcessedRows != 20_000 {
		t.Fatalf("first attempt summary = status %q, processed %d",
			updated.Status, updated.ProcessedRows)
	}

	more, err = actions.ProcessLeadImport(client.Context(), importRecord.ID, importRecord.WorkspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if more {
		t.Fatal("expected the continuation to finish the import")
	}
	updated, err = db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusCompleted ||
		updated.ProcessedRows != rowCount ||
		updated.InsertedCount != rowCount {
		t.Fatalf("continued import summary = status %q, processed %d, inserted %d",
			updated.Status, updated.ProcessedRows, updated.InsertedCount)
	}

	if _, err := actions.ProcessLeadImport(client.Context(), importRecord.ID, importRecord.WorkspaceID); err != nil {
		t.Fatal(err)
	}
	updated, err = db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ProcessedRows != rowCount || updated.InsertedCount != rowCount {
		t.Fatalf("completed retry changed counts: processed %d, inserted %d",
			updated.ProcessedRows, updated.InsertedCount)
	}
}

func TestCancelledLeadImportDoesNotWriteRows(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	importRecord := createLeadImport(
		t,
		client,
		user,
		"first_name,last_name,email\nAda,Lovelace,ada@example.test\n",
		map[string]int{"first_name": 0, "last_name": 1, "email": 2},
		models.LeadImportDuplicateSkip,
	)

	client.ActingAs(&user).
		From(fmt.Sprintf("/lead-imports/%d", importRecord.ID)).
		Post(fmt.Sprintf("/lead-imports/%d/cancel", importRecord.ID), url.Values{}).
		AssertRedirect(fmt.Sprintf("/lead-imports/%d", importRecord.ID))
	client.Attempt(jobs.ProcessLeadImport{
		ImportID:    importRecord.ID,
		WorkspaceID: importRecord.WorkspaceID,
	}).AssertSucceeded()

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusCancelled || updated.ProcessedRows != 0 {
		t.Fatalf("cancelled import = status %q, processed %d", updated.Status, updated.ProcessedRows)
	}
	count, err := db.Table("leads").
		WhereEq("workspace_id", importRecord.WorkspaceID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("cancelled import created %d leads", count)
	}
}

func TestLeadImportDispatchesContinuation(t *testing.T) {
	const rowCount = 20_001
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	var data strings.Builder
	data.WriteString("first_name,last_name,email\n")
	for i := 0; i < rowCount; i++ {
		fmt.Fprintf(&data, "Lead,%d,lead%d@example.test\n", i, i)
	}

	importRecord := createLeadImport(t, client, user, data.String(), map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
	}, models.LeadImportDuplicateAllow)
	pending := []jobs.ProcessLeadImport{{
		ImportID:    importRecord.ID,
		WorkspaceID: importRecord.WorkspaceID,
	}}
	for next := 0; next < len(pending); next++ {
		client.Attempt(pending[next]).AssertSucceeded()
		dispatched := queued.Pushed[jobs.ProcessLeadImport]()
		if len(dispatched) > next {
			pending = append(pending, dispatched[next].Job)
		}
	}
	queued.AssertPushedTimes[jobs.ProcessLeadImport](1)

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusCompleted ||
		updated.ProcessedRows != rowCount ||
		updated.InsertedCount != rowCount {
		t.Fatalf("continuation summary = status %q, processed %d, inserted %d",
			updated.Status, updated.ProcessedRows, updated.InsertedCount)
	}
}

func TestLeadImportJobRequiresItsWorkspaceIdentity(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	importRecord := createLeadImport(t, client, owner, "first_name,last_name,email\nAda,Lovelace,ada@example.com\n", map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
	}, models.LeadImportDuplicateSkip)
	otherWorkspaceID, err := models.WorkspaceIDForUser(client.Context(), other.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := actions.ProcessLeadImport(client.Context(), importRecord.ID, otherWorkspaceID); err == nil {
		t.Fatal("expected import processing to reject a mismatched workspace")
	}

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusQueued || updated.ProcessedRows != 0 {
		t.Fatalf("mismatched workspace job changed import: status=%q processed=%d", updated.Status, updated.ProcessedRows)
	}
	count, err := db.Table("leads").WhereEq("workspace_id", importRecord.WorkspaceID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched workspace job created %d leads", count)
	}
}

func TestLeadImportJobResolvesWorkspaceForLegacyPayload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	owner := client.Create(factories.User)
	importRecord := createLeadImport(t, client, owner, "first_name,last_name,email\nAda,Lovelace,ada@example.com\n", map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
	}, models.LeadImportDuplicateSkip)

	client.Attempt(jobs.ProcessLeadImport{ImportID: importRecord.ID}).AssertSucceeded()

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusCompleted || updated.InsertedCount != 1 {
		t.Fatalf("legacy queued job did not finish its import: status=%q inserted=%d", updated.Status, updated.InsertedCount)
	}
}

func TestLeadImportProcessesOneHundredThousandRows(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)

	var data bytes.Buffer
	writer := csv.NewWriter(&data)
	if err := writer.Write([]string{"first_name", "last_name", "email"}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100_000; i++ {
		if err := writer.Write([]string{"Lead", strconv.Itoa(i), fmt.Sprintf("lead%d@example.test", i)}); err != nil {
			t.Fatal(err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		t.Fatal(err)
	}

	importRecord := createLeadImport(t, client, user, data.String(), map[string]int{
		"first_name": 0,
		"last_name":  1,
		"email":      2,
	}, models.LeadImportDuplicateSkip)
	client.Attempt(jobs.ProcessLeadImport{
		ImportID:    importRecord.ID,
		WorkspaceID: importRecord.WorkspaceID,
	}).AssertSucceeded()

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusCompleted ||
		updated.ProcessedRows != 100_000 ||
		updated.InsertedCount != 100_000 ||
		updated.FailedCount != 0 {
		t.Fatalf("large import summary = status %q, processed %d, inserted %d, failed %d",
			updated.Status, updated.ProcessedRows, updated.InsertedCount, updated.FailedCount)
	}

	count, err := db.Table("leads").WhereEq("user_id", user.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 100_000 {
		t.Fatalf("got %d imported leads, want 100000", count)
	}
}

func BenchmarkLeadImportFiveHundredThousandRows(b *testing.B) {
	b.StopTimer()
	const rowCount = 500_000
	file, err := os.CreateTemp(b.TempDir(), "lead-import-*.csv")
	if err != nil {
		b.Fatal(err)
	}
	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"first_name", "last_name", "email", "notes"}); err != nil {
		b.Fatal(err)
	}
	padding := strings.Repeat("x", 179)
	for i := 0; i < rowCount; i++ {
		if err := writer.Write([]string{"Lead", strconv.Itoa(i), fmt.Sprintf("lead%d@example.test", i), padding}); err != nil {
			b.Fatal(err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		b.Fatal(err)
	}
	if err := file.Close(); err != nil {
		b.Fatal(err)
	}
	fileInfo, err := os.Stat(file.Name())
	if err != nil {
		b.Fatal(err)
	}

	previewFile, err := os.Open(file.Name())
	if err != nil {
		b.Fatal(err)
	}
	preview, err := actions.PreviewLeadCSV(previewFile)
	closeErr := previewFile.Close()
	if err != nil {
		b.Fatal(err)
	}
	if closeErr != nil {
		b.Fatal(closeErr)
	}

	client := tests.New(b, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		b.Fatal(err)
	}
	sourceFile, err := os.Open(file.Name())
	if err != nil {
		b.Fatal(err)
	}
	const storagePath = "lead-imports/500000-rows.csv"
	err = storage.WriteStream(client.Context(), storagePath, sourceFile)
	closeErr = sourceFile.Close()
	if err != nil {
		b.Fatal(err)
	}
	if closeErr != nil {
		b.Fatal(closeErr)
	}

	now := client.Now()
	importRecord, err := db.Table("lead_imports").InsertReturning[models.LeadImport](client.Context(), db.Values{
		"workspace_id":   workspaceID,
		"user_id":        user.ID,
		"status":         models.LeadImportStatusQueued,
		"file_path":      storagePath,
		"file_name":      "500000-rows.csv",
		"file_size":      fileInfo.Size(),
		"headers":        db.NewJSON(preview.Headers),
		"preview_rows":   db.NewJSON(preview.Rows),
		"mapping":        db.NewJSON(map[string]int{"first_name": 0, "last_name": 1, "email": 2}),
		"duplicate_mode": models.LeadImportDuplicateSkip,
		"byte_offset":    preview.ByteOffset,
		"queued_at":      now,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		b.Fatal(err)
	}

	databaseVersion, err := db.SelectOne[string](client.Context(), "select version()")
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.SetBytes(fileInfo.Size())
	queued := queuetest.New(client)
	pending := []jobs.ProcessLeadImport{{
		ImportID:    importRecord.ID,
		WorkspaceID: workspaceID,
	}}
	b.ResetTimer()
	b.StartTimer()
	for next := 0; next < len(pending); next++ {
		client.Attempt(pending[next]).AssertSucceeded()
		dispatched := queued.Pushed[jobs.ProcessLeadImport]()
		if len(dispatched) > next {
			pending = append(pending, dispatched[next].Job)
		}
	}
	b.StopTimer()

	updated, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), importRecord.ID)
	if err != nil {
		b.Fatal(err)
	}
	if updated.Status != models.LeadImportStatusCompleted ||
		updated.ProcessedRows != rowCount ||
		updated.InsertedCount != rowCount ||
		updated.FailedCount != 0 {
		b.Fatalf("large import summary = status %q, processed %d, inserted %d, failed %d",
			updated.Status, updated.ProcessedRows, updated.InsertedCount, updated.FailedCount)
	}
	if dispatched := queued.Pushed[jobs.ProcessLeadImport](); len(dispatched) != len(pending)-1 {
		b.Fatalf("dispatched %d continuations for %d job attempts", len(dispatched), len(pending))
	}

	b.ReportMetric(float64(rowCount), "rows/import")
	b.ReportMetric(float64(fileInfo.Size()), "bytes/import")
	b.Logf(
		"go=%s platform=%s/%s cpus=%d GOMAXPROCS=%d database=isolated RefreshDatabase: %s storage=isolated local fake disk queue=queuetest fake worker=client.Attempt per continuation",
		runtime.Version(),
		runtime.GOOS,
		runtime.GOARCH,
		runtime.NumCPU(),
		runtime.GOMAXPROCS(0),
		databaseVersion,
	)
}

func createLeadCustomFieldDefinition(
	t *testing.T,
	client *laraveltest.Client,
	workspaceID int64,
	key, label string,
	fieldType models.CustomFieldType,
) models.CustomFieldDefinition {
	t.Helper()
	now := client.Now()
	definition, err := db.Table("custom_field_definitions").InsertReturning[models.CustomFieldDefinition](client.Context(), db.Values{
		"workspace_id": workspaceID,
		"key":          key,
		"label":        label,
		"field_type":   fieldType,
		"created_at":   now,
		"updated_at":   now,
	})
	if err != nil {
		t.Fatal(err)
	}

	return definition
}

func assertLeadCustomValue(t *testing.T, client *laraveltest.Client, leadID, definitionID int64, want any) {
	t.Helper()
	value, err := db.Table("lead_custom_values").
		WhereEq("lead_id", leadID).
		WhereEq("custom_field_definition_id", definitionID).
		First[models.LeadCustomValue](client.Context())
	if err != nil {
		t.Fatalf("load custom value for lead %d and definition %d: %v", leadID, definitionID, err)
	}
	if value.Value.V != want {
		t.Errorf("custom value for definition %d = %#v, want %#v", definitionID, value.Value.V, want)
	}
}

func assertLeadCustomValueMissing(t *testing.T, client *laraveltest.Client, leadID, definitionID int64) {
	t.Helper()
	count, err := db.Table("lead_custom_values").
		WhereEq("lead_id", leadID).
		WhereEq("custom_field_definition_id", definitionID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("custom field %d still has a value for lead %d", definitionID, leadID)
	}
}

func createLeadImport(
	t *testing.T,
	client *laraveltest.Client,
	user models.User,
	content string,
	mapping map[string]int,
	duplicateMode string,
) models.LeadImport {
	t.Helper()
	preview, err := actions.PreviewLeadCSV(strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("lead-imports/%d.csv", user.ID)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.Put(client.Context(), path, []byte(content)); err != nil {
		t.Fatal(err)
	}

	now := client.Now()
	importRecord, err := db.Table("lead_imports").InsertReturning[models.LeadImport](client.Context(), db.Values{
		"workspace_id":   workspaceID,
		"user_id":        user.ID,
		"status":         models.LeadImportStatusQueued,
		"file_path":      path,
		"file_name":      "leads.csv",
		"file_size":      len(content),
		"headers":        db.NewJSON(preview.Headers),
		"preview_rows":   db.NewJSON(preview.Rows),
		"mapping":        db.NewJSON(mapping),
		"duplicate_mode": duplicateMode,
		"byte_offset":    preview.ByteOffset,
		"queued_at":      now,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		t.Fatal(err)
	}

	return importRecord
}
