package feature_test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/url"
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

	response := client.ActingAs(&owner).Upload("/lead-imports", nil, webtest.File{
		Field:   "file",
		Name:    "leads.csv",
		Content: []byte("first_name,last_name,email\nAda,Lovelace,ada@example.com\n"),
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
		AssertProp("suggestedMapping.last_name", 1)

	client.ActingAs(&owner).
		Post(fmt.Sprintf("/lead-imports/%d/start", importRecord.ID), url.Values{
			"first_name_column": {"0"},
			"last_name_column":  {"1"},
			"email_column":      {"2"},
			"duplicate_mode":    {"skip"},
		}).
		AssertRedirect(fmt.Sprintf("/lead-imports/%d", importRecord.ID))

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
}

func TestLeadImportDispatchesContinuation(t *testing.T) {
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
