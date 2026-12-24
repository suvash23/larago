package actions

import (
	"context"
	"fmt"
	"io"
	"net/mail"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"

	"app/models"
)

const (
	leadImportChunkSize      = 2_000
	leadImportChunkMaxBytes  = 8 << 20
	leadImportChunksPerJob   = 10
	leadCustomValueBatchSize = 5_000

	leadImportCustomFieldMappingPrefix = "custom_field:"
)

func LeadImportCustomFieldMappingKey(definitionID int64) string {
	return leadImportCustomFieldMappingPrefix + strconv.FormatInt(definitionID, 10)
}

type leadImportChunk struct {
	rows       [][]string
	nextOffset int64
	done       bool
}

type leadCSVRow struct {
	number          int64
	firstName       string
	lastName        string
	email           string
	normalizedEmail string
	phone           string
	company         string
	jobTitle        string
	source          string
	customValues    map[int64]any
	message         string
}

type leadImportChunkResult struct {
	importRecord models.LeadImport
	active       bool
	moved        bool
	completed    bool
}

func ProcessLeadImport(ctx context.Context, importID, workspaceID int64) (bool, error) {
	source, importRecord, exists, err := openLeadImport(ctx, importID, workspaceID)
	if err != nil {
		return false, err
	}
	if !exists {
		return false, nil
	}
	defer source.Close()

	for chunksProcessed := 0; chunksProcessed < leadImportChunksPerJob; {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if importRecord.ByteOffset < 0 || importRecord.ByteOffset > importRecord.FileSize {
			return false, fmt.Errorf("lead import %d has an invalid byte offset", importID)
		}

		chunk, err := readLeadImportChunk(source, importRecord.ByteOffset)
		if err != nil {
			return false, err
		}

		result, err := processLeadImportChunk(ctx, importRecord, chunk)
		if err != nil {
			return false, err
		}
		if !result.active {
			return false, nil
		}
		importRecord = result.importRecord
		if result.moved {
			continue
		}
		if result.completed || chunk.done {
			return false, nil
		}
		chunksProcessed++
	}

	return true, nil
}

func openLeadImport(ctx context.Context, importID, workspaceID int64) (*storage.File, models.LeadImport, bool, error) {
	imports, err := db.Table("lead_imports").
		WhereEq("id", importID).
		Limit(1).
		Get[models.LeadImport](ctx)
	if err != nil {
		return nil, models.LeadImport{}, false, fmt.Errorf("load lead import %d: %w", importID, err)
	}
	if len(imports) == 0 {
		return nil, models.LeadImport{}, false, nil
	}
	importRecord := imports[0]
	if importRecord.WorkspaceID != workspaceID {
		return nil, models.LeadImport{}, false,
			fmt.Errorf("lead import %d does not belong to workspace %d", importID, workspaceID)
	}
	if isTerminalLeadImport(importRecord.Status) {
		return nil, importRecord, false, nil
	}

	file, err := storage.ReadStream(ctx, importRecord.FilePath)
	if err != nil {
		return nil, models.LeadImport{}, false, fmt.Errorf("open CSV for lead import %d: %w", importID, err)
	}

	return file, importRecord, true, nil
}

func readLeadImportChunk(source io.ReadSeeker, offset int64) (leadImportChunk, error) {
	if _, err := source.Seek(offset, io.SeekStart); err != nil {
		return leadImportChunk{}, fmt.Errorf("seek lead import file to byte %d: %w", offset, err)
	}

	reader := newLeadCSVReader(source)
	chunk := leadImportChunk{rows: make([][]string, 0, leadImportChunkSize)}
	for len(chunk.rows) < leadImportChunkSize {
		row, err := reader.Read()
		if err == io.EOF {
			chunk.done = true
			break
		}
		if err != nil {
			return leadImportChunk{}, invalidLeadCSV(err)
		}
		chunk.rows = append(chunk.rows, row)
		if reader.InputOffset() >= leadImportChunkMaxBytes {
			break
		}
	}
	chunk.nextOffset = offset + reader.InputOffset()

	return chunk, nil
}

func processLeadImportChunk(ctx context.Context, importRecord models.LeadImport, chunk leadImportChunk) (leadImportChunkResult, error) {
	result := leadImportChunkResult{}
	err := db.Transaction(ctx, func(tx context.Context) error {
		imports, err := db.Table("lead_imports").
			WhereEq("id", importRecord.ID).
			WhereEq("workspace_id", importRecord.WorkspaceID).
			LockForUpdate().
			Limit(1).
			Get[models.LeadImport](tx)
		if err != nil {
			return err
		}
		if len(imports) == 0 {
			return nil
		}

		current := imports[0]
		result.importRecord = current
		if current.Status != models.LeadImportStatusProcessing &&
			current.Status != models.LeadImportStatusQueued {
			return nil
		}
		result.active = true
		if current.ByteOffset != importRecord.ByteOffset {
			result.moved = true
			return nil
		}
		now := date.Now(tx)
		values := db.Values{
			"status":     models.LeadImportStatusProcessing,
			"updated_at": now,
		}
		current.Status = models.LeadImportStatusProcessing
		current.UpdatedAt = now
		if current.StartedAt == nil {
			current.StartedAt = &now
			values["started_at"] = now
		}
		if len(chunk.rows) == 0 && chunk.done {
			current.Status = models.LeadImportStatusCompleted
			current.FinishedAt = &now
			values["status"] = models.LeadImportStatusCompleted
			values["finished_at"] = now
			_, err := db.Table("lead_imports").
				WhereEq("id", importRecord.ID).
				WhereEq("workspace_id", importRecord.WorkspaceID).
				Update(tx, values)
			result.completed = err == nil
			result.importRecord = current
			return err
		}

		customFields, customFieldIDs, err := mappedLeadImportCustomFields(tx, current)
		if err != nil {
			return err
		}

		rows := make([]leadCSVRow, len(chunk.rows))
		for i, record := range chunk.rows {
			rows[i] = parseLeadCSVRow(
				record,
				current.Mapping.V,
				current.Headers.V,
				current.ProcessedRows+int64(i)+2,
				customFields,
			)
		}
		counts, err := applyLeadCSVRows(tx, current, rows, customFieldIDs)
		if err != nil {
			return err
		}
		current.ByteOffset = chunk.nextOffset
		current.ProcessedRows += int64(len(rows))
		current.InsertedCount += counts.inserted
		current.UpdatedCount += counts.updated
		current.SkippedCount += counts.skipped
		current.FailedCount += counts.failed
		values["byte_offset"] = current.ByteOffset
		values["processed_rows"] = current.ProcessedRows
		values["inserted_count"] = current.InsertedCount
		values["updated_count"] = current.UpdatedCount
		values["skipped_count"] = current.SkippedCount
		values["failed_count"] = current.FailedCount
		if chunk.done {
			current.Status = models.LeadImportStatusCompleted
			current.FinishedAt = &now
			values["status"] = models.LeadImportStatusCompleted
			values["finished_at"] = now
			result.completed = true
		}
		_, err = db.Table("lead_imports").
			WhereEq("id", importRecord.ID).
			WhereEq("workspace_id", importRecord.WorkspaceID).
			Update(tx, values)
		result.importRecord = current

		return err
	})
	if err != nil {
		return result, fmt.Errorf("process lead import %d: %w", importRecord.ID, err)
	}

	return result, nil
}

type leadCSVCounts struct {
	inserted int64
	updated  int64
	skipped  int64
	failed   int64
}

func applyLeadCSVRows(
	ctx context.Context,
	importRecord models.LeadImport,
	rows []leadCSVRow,
	customFieldIDs []int64,
) (leadCSVCounts, error) {
	counts := leadCSVCounts{}
	if importRecord.DuplicateMode != models.LeadImportDuplicateSkip &&
		importRecord.DuplicateMode != models.LeadImportDuplicateUpdate &&
		importRecord.DuplicateMode != models.LeadImportDuplicateAllow {
		return counts, fmt.Errorf("%w: unknown duplicate mode %q", ErrInvalidLeadCSV, importRecord.DuplicateMode)
	}

	now := date.Now(ctx)
	validEmails := make([]string, 0, len(rows))
	seenEmails := make(map[string]struct{}, len(rows))
	errorRows := make([]db.Values, 0)
	for _, row := range rows {
		if row.message != "" {
			errorRows = append(errorRows, db.Values{
				"import_id":  importRecord.ID,
				"row_number": row.number,
				"message":    row.message,
			})
			continue
		}
		if row.normalizedEmail != "" {
			if _, seen := seenEmails[row.normalizedEmail]; !seen {
				seenEmails[row.normalizedEmail] = struct{}{}
				validEmails = append(validEmails, row.normalizedEmail)
			}
		}
	}

	existingByEmail := make(map[string]models.Lead, len(validEmails))
	if importRecord.DuplicateMode != models.LeadImportDuplicateAllow && len(validEmails) > 0 {
		workspaces, err := db.Table("workspaces").
			WhereEq("id", importRecord.WorkspaceID).
			LockForUpdate().
			Limit(1).
			Get[models.Workspace](ctx)
		if err != nil {
			return counts, err
		}
		if len(workspaces) == 0 {
			return counts, fmt.Errorf("lead import %d has no workspace", importRecord.ID)
		}

		existing, err := db.Table("leads").
			WhereEq("workspace_id", importRecord.WorkspaceID).
			WhereIn("normalized_email", validEmails).
			WhereNull("archived_at").
			OrderBy("normalized_email").
			OrderBy("id").
			LockForUpdate().
			Get[models.Lead](ctx)
		if err != nil {
			return counts, err
		}
		for _, lead := range existing {
			if lead.NormalizedEmail != nil {
				if _, exists := existingByEmail[*lead.NormalizedEmail]; !exists {
					existingByEmail[*lead.NormalizedEmail] = lead
				}
			}
		}
	}

	insertRows := make([]leadCSVRow, 0, len(rows))
	insertRowByEmail := make(map[string]int, len(rows))
	updates := make(map[int64]leadCSVRow)
	for _, row := range rows {
		if row.message != "" {
			counts.failed++
			continue
		}
		if importRecord.DuplicateMode == models.LeadImportDuplicateAllow || row.normalizedEmail == "" {
			insertRows = append(insertRows, row)
			counts.inserted++
			continue
		}

		if lead, exists := existingByEmail[row.normalizedEmail]; exists {
			if importRecord.DuplicateMode == models.LeadImportDuplicateSkip {
				counts.skipped++
				continue
			}
			updates[lead.ID] = row
			counts.updated++
			continue
		}

		if index, exists := insertRowByEmail[row.normalizedEmail]; exists {
			if importRecord.DuplicateMode == models.LeadImportDuplicateSkip {
				counts.skipped++
				continue
			}
			insertRows[index] = row
			counts.updated++
			continue
		}

		insertRowByEmail[row.normalizedEmail] = len(insertRows)
		insertRows = append(insertRows, row)
		counts.inserted++
	}

	if len(insertRows) > 0 {
		if err := insertLeadImportRows(ctx, importRecord, insertRows, customFieldIDs, now); err != nil {
			return counts, fmt.Errorf("insert leads for import %d: %w", importRecord.ID, err)
		}
	}
	updateIDs := make([]int64, 0, len(updates))
	for id := range updates {
		updateIDs = append(updateIDs, id)
	}
	slices.Sort(updateIDs)
	updateColumns := []string{"first_name", "last_name", "updated_at"}
	for _, field := range []string{"email", "phone", "company", "job_title", "source"} {
		if _, mapped := importRecord.Mapping.V[field]; !mapped {
			continue
		}
		updateColumns = append(updateColumns, field)
		if field == "email" {
			updateColumns = append(updateColumns, "normalized_email")
		}
	}
	updateRows := make([]db.Values, 0, len(updateIDs))
	for _, id := range updateIDs {
		values := leadUpdateValues(updates[id], importRecord.Mapping.V, now)
		values["id"] = id
		values["workspace_id"] = importRecord.WorkspaceID
		updateRows = append(updateRows, values)
	}
	if len(updateRows) > 0 {
		if _, err := db.Table("leads").Upsert(ctx, updateRows, []string{"id"}, updateColumns); err != nil {
			return counts, fmt.Errorf("update leads for import %d: %w", importRecord.ID, err)
		}
	}
	if len(updateIDs) > 0 && len(customFieldIDs) > 0 {
		if _, err := db.Table("lead_custom_values").
			WhereEq("workspace_id", importRecord.WorkspaceID).
			WhereIn("lead_id", updateIDs).
			WhereIn("custom_field_definition_id", customFieldIDs).
			Delete(ctx); err != nil {
			return counts, fmt.Errorf("clear mapped custom values for import %d: %w", importRecord.ID, err)
		}
		writer := leadCustomValueWriter{ctx: ctx, workspaceID: importRecord.WorkspaceID, now: now}
		for _, id := range updateIDs {
			if err := writer.add(id, updates[id].customValues); err != nil {
				return counts, fmt.Errorf("store mapped custom values for import %d: %w", importRecord.ID, err)
			}
		}
		if err := writer.flush(); err != nil {
			return counts, fmt.Errorf("store mapped custom values for import %d: %w", importRecord.ID, err)
		}
	}
	if len(errorRows) > 0 {
		if err := db.Table("lead_import_errors").Insert(ctx, errorRows...); err != nil {
			return counts, fmt.Errorf("record row errors for import %d: %w", importRecord.ID, err)
		}
	}

	return counts, nil
}

func parseLeadCSVRow(
	record []string,
	mapping map[string]int,
	headers []string,
	rowNumber int64,
	customFields map[int64]models.CustomFieldDefinition,
) leadCSVRow {
	row := leadCSVRow{number: rowNumber, customValues: make(map[int64]any, len(customFields))}
	for _, column := range mapping {
		if column < 0 || column >= len(headers) {
			row.message = "The field mapping refers to a missing column."
			return row
		}
	}
	if len(record) != len(headers) {
		row.message = "The number of columns does not match the CSV header."
		return row
	}

	value := func(field string) string {
		column, exists := mapping[field]
		if !exists {
			return ""
		}
		return strings.TrimSpace(record[column])
	}
	row.firstName = value("first_name")
	row.lastName = value("last_name")
	if row.firstName == "" || row.lastName == "" {
		row.message = "First name and last name are required."
		return row
	}
	if exceedsLeadFieldLimit(row.firstName) || exceedsLeadFieldLimit(row.lastName) {
		row.message = "A name exceeds the 255-character field limit."
		return row
	}

	row.email = value("email")
	if row.email != "" {
		address, err := mail.ParseAddress(row.email)
		if err != nil || address.Address != row.email || exceedsLeadFieldLimit(row.email) {
			row.message = "The email address is invalid or exceeds 255 characters."
			return row
		}
		row.normalizedEmail = NormalizeLeadEmail(row.email)
	}
	row.phone = value("phone")
	row.company = value("company")
	row.jobTitle = value("job_title")
	row.source = value("source")
	if exceedsLeadFieldLimit(row.phone) ||
		exceedsLeadFieldLimit(row.company) ||
		exceedsLeadFieldLimit(row.jobTitle) ||
		exceedsLeadFieldLimit(row.source) {
		row.message = "A field exceeds the 255-character limit."
		return row
	}

	for id, definition := range customFields {
		column, mapped := mapping[LeadImportCustomFieldMappingKey(id)]
		if !mapped {
			continue
		}
		raw := strings.TrimSpace(record[column])
		if raw == "" {
			continue
		}
		value, err := parseLeadCustomValue(definition, raw)
		if err != nil {
			row.message = err.Error()
			return row
		}
		row.customValues[id] = value
	}

	return row
}

func mappedLeadImportCustomFields(
	ctx context.Context,
	importRecord models.LeadImport,
) (map[int64]models.CustomFieldDefinition, []int64, error) {
	ids := make([]int64, 0)
	for key := range importRecord.Mapping.V {
		if !strings.HasPrefix(key, leadImportCustomFieldMappingPrefix) {
			continue
		}
		idText := strings.TrimPrefix(key, leadImportCustomFieldMappingPrefix)
		id, err := strconv.ParseInt(idText, 10, 64)
		if err != nil || id < 1 || strconv.FormatInt(id, 10) != idText {
			return nil, nil, fmt.Errorf("%w: invalid custom field mapping %q", ErrInvalidLeadCSV, key)
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, nil, nil
	}

	slices.Sort(ids)
	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			return nil, nil, fmt.Errorf("%w: custom field %d is mapped more than once", ErrInvalidLeadCSV, ids[i])
		}
	}

	definitions, err := db.Table("custom_field_definitions").
		WhereEq("workspace_id", importRecord.WorkspaceID).
		WhereIn("id", ids).
		OrderBy("id").
		Get[models.CustomFieldDefinition](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load mapped custom fields for workspace %d: %w", importRecord.WorkspaceID, err)
	}
	if len(definitions) != len(ids) {
		return nil, nil, fmt.Errorf("%w: a mapped custom field is no longer available in this workspace", ErrInvalidLeadCSV)
	}

	byID := make(map[int64]models.CustomFieldDefinition, len(definitions))
	for _, definition := range definitions {
		byID[definition.ID] = definition
	}

	return byID, ids, nil
}

func insertLeadImportRows(
	ctx context.Context,
	importRecord models.LeadImport,
	rows []leadCSVRow,
	customFieldIDs []int64,
	now time.Time,
) error {
	regularRows := make([]db.Values, 0, len(rows))
	customRows := make([]leadCSVRow, 0, len(rows))
	for _, row := range rows {
		if len(row.customValues) == 0 {
			regularRows = append(regularRows, leadInsertValues(importRecord.WorkspaceID, importRecord.UserID, row, now))
			continue
		}
		customRows = append(customRows, row)
	}
	if len(regularRows) > 0 {
		if err := db.Table("leads").Insert(ctx, regularRows...); err != nil {
			return err
		}
	}
	if len(customRows) == 0 {
		return nil
	}
	if len(customFieldIDs) == 0 {
		return fmt.Errorf("%w: custom values were parsed without a field mapping", ErrInvalidLeadCSV)
	}

	emailCounts := make(map[string]int, len(customRows))
	for _, row := range customRows {
		if row.normalizedEmail != "" {
			emailCounts[row.normalizedEmail]++
		}
	}

	batchRows := make([]leadCSVRow, 0, len(customRows))
	batchValues := make([]db.Values, 0, len(customRows))
	singleRows := make([]leadCSVRow, 0)
	for _, row := range customRows {
		if row.normalizedEmail == "" || emailCounts[row.normalizedEmail] > 1 {
			singleRows = append(singleRows, row)
			continue
		}
		batchRows = append(batchRows, row)
		batchValues = append(batchValues, leadInsertValues(importRecord.WorkspaceID, importRecord.UserID, row, now))
	}

	writer := leadCustomValueWriter{ctx: ctx, workspaceID: importRecord.WorkspaceID, now: now}
	if len(batchValues) > 0 {
		inserted, err := db.Table("leads").
			Select("id", "normalized_email").
			InsertReturning[[]models.Lead](ctx, batchValues...)
		if err != nil {
			return err
		}
		insertedByEmail := make(map[string]int64, len(inserted))
		for _, lead := range inserted {
			if lead.NormalizedEmail == nil {
				return fmt.Errorf("lead insert for import %d returned a row without an email", importRecord.ID)
			}
			email := *lead.NormalizedEmail
			if _, exists := insertedByEmail[email]; exists {
				return fmt.Errorf("lead insert for import %d returned duplicate email %q", importRecord.ID, email)
			}
			insertedByEmail[email] = lead.ID
		}
		if len(insertedByEmail) != len(batchRows) {
			return fmt.Errorf("lead insert for import %d returned %d rows, expected %d", importRecord.ID, len(insertedByEmail), len(batchRows))
		}
		for _, row := range batchRows {
			leadID, exists := insertedByEmail[row.normalizedEmail]
			if !exists {
				return fmt.Errorf("lead insert for import %d did not return email %q", importRecord.ID, row.normalizedEmail)
			}
			if err := writer.add(leadID, row.customValues); err != nil {
				return err
			}
		}
	}

	for _, row := range singleRows {
		lead, err := db.Table("leads").
			Select("id").
			InsertReturning[models.Lead](ctx, leadInsertValues(importRecord.WorkspaceID, importRecord.UserID, row, now))
		if err != nil {
			return err
		}
		if err := writer.add(lead.ID, row.customValues); err != nil {
			return err
		}
	}

	return writer.flush()
}

type leadCustomValueWriter struct {
	ctx         context.Context
	workspaceID int64
	now         time.Time
	rows        []db.Values
}

func (w *leadCustomValueWriter) add(leadID int64, values map[int64]any) error {
	for definitionID, value := range values {
		w.rows = append(w.rows, db.Values{
			"workspace_id":               w.workspaceID,
			"lead_id":                    leadID,
			"custom_field_definition_id": definitionID,
			"value":                      db.NewJSON[any](value),
			"created_at":                 w.now,
			"updated_at":                 w.now,
		})
		if len(w.rows) == leadCustomValueBatchSize {
			if err := w.flush(); err != nil {
				return err
			}
		}
	}

	return nil
}

func (w *leadCustomValueWriter) flush() error {
	if len(w.rows) == 0 {
		return nil
	}
	if err := db.Table("lead_custom_values").Insert(w.ctx, w.rows...); err != nil {
		return err
	}
	w.rows = w.rows[:0]

	return nil
}

func exceedsLeadFieldLimit(value string) bool {
	return utf8.RuneCountInString(value) > 255
}

func leadInsertValues(workspaceID int64, userID *int64, row leadCSVRow, now time.Time) db.Values {
	return db.Values{
		"workspace_id":     workspaceID,
		"user_id":          userID,
		"first_name":       row.firstName,
		"last_name":        row.lastName,
		"email":            nullableLeadValue(row.email),
		"normalized_email": nullableLeadValue(row.normalizedEmail),
		"phone":            nullableLeadValue(row.phone),
		"company":          nullableLeadValue(row.company),
		"job_title":        nullableLeadValue(row.jobTitle),
		"source":           nullableLeadValue(row.source),
		"created_at":       now,
		"updated_at":       now,
	}
}

func leadUpdateValues(row leadCSVRow, mapping map[string]int, now time.Time) db.Values {
	values := db.Values{
		"first_name": row.firstName,
		"last_name":  row.lastName,
		"updated_at": now,
	}
	if _, mapped := mapping["email"]; mapped {
		values["email"] = nullableLeadValue(row.email)
		values["normalized_email"] = nullableLeadValue(row.normalizedEmail)
	}
	if _, mapped := mapping["phone"]; mapped {
		values["phone"] = nullableLeadValue(row.phone)
	}
	if _, mapped := mapping["company"]; mapped {
		values["company"] = nullableLeadValue(row.company)
	}
	if _, mapped := mapping["job_title"]; mapped {
		values["job_title"] = nullableLeadValue(row.jobTitle)
	}
	if _, mapped := mapping["source"]; mapped {
		values["source"] = nullableLeadValue(row.source)
	}

	return values
}

func nullableLeadValue(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func isTerminalLeadImport(status string) bool {
	return status == models.LeadImportStatusCompleted ||
		status == models.LeadImportStatusFailed ||
		status == models.LeadImportStatusCancelled
}
