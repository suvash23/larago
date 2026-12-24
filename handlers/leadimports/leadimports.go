package leadimports

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers"
	"app/jobs"
	"app/models"
)

const (
	maxLeadImportBytes   = int64(512 << 20)
	MaxUploadRequestSize = int64(513 << 20)
)

type importSummary struct {
	ID            int64      `json:"id"`
	Status        string     `json:"status"`
	FileName      string     `json:"file_name"`
	FileSize      int64      `json:"file_size"`
	ByteOffset    int64      `json:"byte_offset"`
	ProcessedRows int64      `json:"processed_rows"`
	InsertedCount int64      `json:"inserted_count"`
	UpdatedCount  int64      `json:"updated_count"`
	SkippedCount  int64      `json:"skipped_count"`
	FailedCount   int64      `json:"failed_count"`
	ErrorMessage  *string    `json:"error_message"`
	QueuedAt      *time.Time `json:"queued_at"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

type importTimings struct {
	QueueWaitMilliseconds  int64 `json:"queue_wait_milliseconds"`
	ProcessingMilliseconds int64 `json:"processing_milliseconds"`
	TotalMilliseconds      int64 `json:"total_milliseconds"`
}

type customFieldOption struct {
	ID        int64                  `json:"id"`
	Key       string                 `json:"key"`
	Label     string                 `json:"label"`
	FieldType models.CustomFieldType `json:"field_type"`
}

func Index(r *web.Request) *web.Response {
	workspaceID, err := handlers.ActiveWorkspaceID(r)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead imports workspace lookup failed", err)
	}

	imports, err := db.Table("lead_imports").
		WhereEq("workspace_id", workspaceID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(50).
		Get[models.LeadImport](r)
	if err != nil {
		slog.ErrorContext(r.Context(), "lead imports index query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	summaries := make([]importSummary, len(imports))
	for i, importRecord := range imports {
		summaries[i] = summarizeImport(importRecord)
	}

	return inertia.Render("LeadImports/Index", inertia.Props{"imports": summaries})
}

func Create(r *web.Request) *web.Response {
	if _, err := handlers.ActiveWorkspaceID(r); err != nil {
		return handlers.WorkspaceFailure(r, "lead import creation workspace lookup failed", err)
	}

	return inertia.Render("LeadImports/Create", inertia.Props{"maxFileBytes": maxLeadImportBytes})
}

func Store(r *web.Request) *web.Response {
	workspaceID, err := handlers.ActiveWorkspaceID(r)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead import upload workspace lookup failed", err)
	}

	form, err := r.Validate[StoreLeadImport]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	preview, err := actions.PreviewLeadCSV(file)
	closeErr := file.Close()
	if err != nil {
		slog.ErrorContext(r.Context(), "validated lead CSV could not be previewed", "error", err)
		return web.Abort(http.StatusUnprocessableEntity)
	}
	if closeErr != nil {
		return web.Fail(closeErr)
	}

	filePath, err := form.File.Store(r, storage.From(r), "lead-imports")
	if err != nil {
		slog.ErrorContext(r.Context(), "lead import upload storage failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	now := date.Now(r)
	created, err := db.Table("lead_imports").InsertReturning[models.LeadImport](r, db.Values{
		"workspace_id":   workspaceID,
		"user_id":        models.CurrentUser(r.Context()).ID,
		"status":         models.LeadImportStatusMapping,
		"file_path":      filePath,
		"file_name":      safeFileName(form.File.Name),
		"file_size":      form.File.Size,
		"headers":        db.NewJSON(preview.Headers),
		"preview_rows":   db.NewJSON(preview.Rows),
		"mapping":        db.NewJSON(map[string]int{}),
		"duplicate_mode": models.LeadImportDuplicateSkip,
		"byte_offset":    preview.ByteOffset,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		if deleteErr := storage.From(r).Delete(r, filePath); deleteErr != nil {
			slog.ErrorContext(r.Context(), "failed to remove upload after import creation failed",
				"file_path", filePath, "error", deleteErr)
		}
		slog.ErrorContext(r.Context(), "lead import record creation failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	return web.Redirect(fmt.Sprintf("/lead-imports/%d/mapping", created.ID))
}

func Edit(r *web.Request) *web.Response {
	importID, response := pathImportID(r)
	if response != nil {
		return response
	}
	importRecord, found, err := ownedImport(r, importID)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead import mapping lookup failed", err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}
	if importRecord.Status != models.LeadImportStatusMapping {
		return web.Redirect(fmt.Sprintf("/lead-imports/%d", importRecord.ID))
	}
	definitions, err := workspaceCustomFieldDefinitions(r, importRecord.WorkspaceID)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead import custom field lookup failed", err)
	}

	return inertia.Render("LeadImports/Mapping", inertia.Props{
		"import":           importRecord,
		"suggestedMapping": actions.SuggestLeadCSVMapping(importRecord.Headers.V),
		"customFields":     customFieldOptions(definitions),
	})
}

func Start(r *web.Request) *web.Response {
	importID, response := pathImportID(r)
	if response != nil {
		return response
	}
	importRecord, found, err := ownedImport(r, importID)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead import lookup failed", err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}
	if importRecord.Status != models.LeadImportStatusMapping {
		return web.Redirect(fmt.Sprintf("/lead-imports/%d", importRecord.ID))
	}

	form, err := r.Bind[StartLeadImport]()
	if err != nil {
		return web.Fail(err)
	}
	definitions, err := workspaceCustomFieldDefinitions(r, importRecord.WorkspaceID)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead import custom field validation lookup failed", err)
	}
	form.headerCount = len(importRecord.Headers.V)
	form.customFieldDefinitions = definitions
	failed, err := validation.Validate(r, &form)
	if err != nil {
		return web.Fail(err)
	}
	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}

	now := date.Now(r)
	mapping := form.mapping()
	queued := false
	err = db.Transaction(r, func(tx context.Context) error {
		imports, err := db.Table("lead_imports").
			WhereEq("id", importRecord.ID).
			WhereEq("workspace_id", importRecord.WorkspaceID).
			LockForUpdate().
			Limit(1).
			Get[models.LeadImport](tx)
		if err != nil {
			return err
		}
		if len(imports) == 0 || imports[0].Status != models.LeadImportStatusMapping {
			return nil
		}

		_, err = db.Table("lead_imports").
			WhereEq("id", importRecord.ID).
			WhereEq("workspace_id", importRecord.WorkspaceID).
			Update(tx, db.Values{
				"mapping":        db.NewJSON(mapping),
				"duplicate_mode": form.DuplicateMode,
				"status":         models.LeadImportStatusQueued,
				"queued_at":      now,
				"updated_at":     now,
			})
		queued = err == nil

		return err
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "lead import could not be queued", "import_id", importRecord.ID, "error", err)
		return web.Abort(http.StatusInternalServerError)
	}
	if !queued {
		return web.Redirect(fmt.Sprintf("/lead-imports/%d", importRecord.ID))
	}

	if _, err := queue.Dispatch(r, jobs.ProcessLeadImport{
		ImportID:    importRecord.ID,
		WorkspaceID: importRecord.WorkspaceID,
	}); err != nil {
		_, updateErr := db.Table("lead_imports").
			WhereEq("id", importRecord.ID).
			WhereEq("workspace_id", importRecord.WorkspaceID).
			WhereEq("status", models.LeadImportStatusQueued).
			Update(r, db.Values{
				"status":     models.LeadImportStatusMapping,
				"queued_at":  nil,
				"updated_at": date.Now(r),
			})
		if updateErr != nil {
			slog.ErrorContext(r.Context(), "failed to restore lead import after dispatch failure",
				"import_id", importRecord.ID, "error", updateErr)
		}
		slog.ErrorContext(r.Context(), "lead import job dispatch failed", "import_id", importRecord.ID, "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	return web.Redirect(fmt.Sprintf("/lead-imports/%d", importRecord.ID))
}

func Show(r *web.Request) *web.Response {
	importID, response := pathImportID(r)
	if response != nil {
		return response
	}
	importRecord, found, err := ownedImport(r, importID)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead import results lookup failed", err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}

	errors, err := db.Table("lead_import_errors").
		WhereEq("import_id", importRecord.ID).
		OrderBy("row_number").
		Limit(20).
		Get[models.LeadImportError](r)
	if err != nil {
		slog.ErrorContext(r.Context(), "lead import row errors query failed",
			"import_id", importRecord.ID, "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	now := date.Now(r)
	return inertia.Render("LeadImports/Show", inertia.Props{
		"import":  summarizeImport(importRecord),
		"timings": calculateTimings(importRecord, now),
		"errors":  errors,
	})
}

func Cancel(r *web.Request) *web.Response {
	importID, response := pathImportID(r)
	if response != nil {
		return response
	}
	importRecord, found, err := ownedImport(r, importID)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead import cancellation lookup failed", err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}
	if importRecord.Status == models.LeadImportStatusMapping ||
		importRecord.Status == models.LeadImportStatusQueued ||
		importRecord.Status == models.LeadImportStatusProcessing {
		now := date.Now(r)
		_, err := db.Table("lead_imports").
			WhereEq("id", importRecord.ID).
			WhereEq("workspace_id", importRecord.WorkspaceID).
			WhereIn("status", []string{
				models.LeadImportStatusMapping,
				models.LeadImportStatusQueued,
				models.LeadImportStatusProcessing,
			}).
			Update(r, db.Values{
				"status":       models.LeadImportStatusCancelled,
				"cancelled_at": now,
				"finished_at":  now,
				"updated_at":   now,
			})
		if err != nil {
			slog.ErrorContext(r.Context(), "lead import cancellation failed",
				"import_id", importRecord.ID, "error", err)
			return web.Abort(http.StatusInternalServerError)
		}
	}

	return web.Redirect(fmt.Sprintf("/lead-imports/%d", importRecord.ID))
}

func Errors(r *web.Request) *web.Response {
	importID, response := pathImportID(r)
	if response != nil {
		return response
	}
	importRecord, found, err := ownedImport(r, importID)
	if err != nil {
		return handlers.WorkspaceFailure(r, "lead import error download lookup failed", err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}

	return web.StreamDownload(fmt.Sprintf("lead-import-%d-errors.csv", importRecord.ID), func(output io.Writer) error {
		writer := csv.NewWriter(output)
		if err := writer.Write([]string{"row_number", "error"}); err != nil {
			return err
		}

		for row, err := range db.Table("lead_import_errors").
			WhereEq("import_id", importRecord.ID).
			LazyByID[models.LeadImportError](r, 500, "id") {
			if err != nil {
				return err
			}
			if err := writer.Write([]string{fmt.Sprint(row.RowNumber), row.Message}); err != nil {
				return err
			}
		}

		writer.Flush()
		return writer.Error()
	})
}

func pathImportID(r *web.Request) (int64, *web.Response) {
	id, err := r.PathInt("id")
	if err != nil {
		return 0, web.Abort(http.StatusBadRequest)
	}

	return id, nil
}

func ownedImport(r *web.Request, id int64) (models.LeadImport, bool, error) {
	workspaceID, err := handlers.ActiveWorkspaceID(r)
	if err != nil {
		return models.LeadImport{}, false, err
	}

	imports, err := db.Table("lead_imports").
		WhereEq("id", id).
		WhereEq("workspace_id", workspaceID).
		Limit(1).
		Get[models.LeadImport](r)
	if err != nil {
		return models.LeadImport{}, false, err
	}
	if len(imports) == 0 {
		return models.LeadImport{}, false, nil
	}

	return imports[0], true, nil
}

func summarizeImport(importRecord models.LeadImport) importSummary {
	return importSummary{
		ID:            importRecord.ID,
		Status:        importRecord.Status,
		FileName:      importRecord.FileName,
		FileSize:      importRecord.FileSize,
		ByteOffset:    importRecord.ByteOffset,
		ProcessedRows: importRecord.ProcessedRows,
		InsertedCount: importRecord.InsertedCount,
		UpdatedCount:  importRecord.UpdatedCount,
		SkippedCount:  importRecord.SkippedCount,
		FailedCount:   importRecord.FailedCount,
		ErrorMessage:  importRecord.ErrorMessage,
		QueuedAt:      importRecord.QueuedAt,
		StartedAt:     importRecord.StartedAt,
		FinishedAt:    importRecord.FinishedAt,
		CreatedAt:     importRecord.CreatedAt,
	}
}

func workspaceCustomFieldDefinitions(ctx context.Context, workspaceID int64) ([]models.CustomFieldDefinition, error) {
	return db.Table("custom_field_definitions").
		WhereEq("workspace_id", workspaceID).
		OrderBy("id").
		Get[models.CustomFieldDefinition](ctx)
}

func customFieldOptions(definitions []models.CustomFieldDefinition) []customFieldOption {
	options := make([]customFieldOption, len(definitions))
	for i, definition := range definitions {
		options[i] = customFieldOption{
			ID:        definition.ID,
			Key:       definition.Key,
			Label:     definition.Label,
			FieldType: definition.FieldType,
		}
	}

	return options
}

func calculateTimings(importRecord models.LeadImport, now time.Time) importTimings {
	return importTimings{
		QueueWaitMilliseconds:  elapsedMilliseconds(importRecord.QueuedAt, importRecord.StartedAt, now),
		ProcessingMilliseconds: elapsedMilliseconds(importRecord.StartedAt, importRecord.FinishedAt, now),
		TotalMilliseconds:      elapsedMilliseconds(&importRecord.CreatedAt, importRecord.FinishedAt, now),
	}
}

func elapsedMilliseconds(start, finish *time.Time, now time.Time) int64 {
	if start == nil {
		return 0
	}
	end := now
	if finish != nil {
		end = *finish
	}
	if end.Before(*start) {
		return 0
	}

	return end.Sub(*start).Milliseconds()
}

func safeFileName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "" || name == "." {
		return "leads.csv"
	}
	if utf8.RuneCountInString(name) > 255 {
		runes := []rune(name)
		name = string(runes[:255])
	}

	return name
}
