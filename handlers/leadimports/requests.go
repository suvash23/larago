package leadimports

import (
	"context"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreLeadImport struct {
	File *web.Upload `json:"file"`
}

func (f *StoreLeadImport) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(
			&f.File,
			rule.Required,
			rule.File,
			rule.Extensions("csv"),
			rule.Max(maxLeadImportBytes/1024),
			readableLeadCSV{},
		),
	)
}

type StartLeadImport struct {
	FirstNameColumn        *int            `json:"first_name_column"`
	LastNameColumn         *int            `json:"last_name_column"`
	EmailColumn            *int            `json:"email_column"`
	PhoneColumn            *int            `json:"phone_column"`
	CompanyColumn          *int            `json:"company_column"`
	JobTitleColumn         *int            `json:"job_title_column"`
	SourceColumn           *int            `json:"source_column"`
	CustomFieldColumns     map[string]*int `json:"custom_field_columns"`
	DuplicateMode          string          `json:"duplicate_mode"`
	headerCount            int
	customFieldDefinitions []models.CustomFieldDefinition
}

func (f *StartLeadImport) Rules() validation.Rules {
	maxColumn := f.headerCount - 1
	return validation.For(f,
		rule.Field(&f.FirstNameColumn, rule.Required, rule.Min(0), rule.Max(maxColumn), distinctColumns{form: f}),
		rule.Field(&f.LastNameColumn, rule.Required, rule.Min(0), rule.Max(maxColumn)),
		rule.Field(&f.EmailColumn, rule.Min(0), rule.Max(maxColumn)),
		rule.Field(&f.PhoneColumn, rule.Min(0), rule.Max(maxColumn)),
		rule.Field(&f.CompanyColumn, rule.Min(0), rule.Max(maxColumn)),
		rule.Field(&f.JobTitleColumn, rule.Min(0), rule.Max(maxColumn)),
		rule.Field(&f.SourceColumn, rule.Min(0), rule.Max(maxColumn)),
		rule.Field(&f.CustomFieldColumns, validCustomFieldColumns{form: f}),
		rule.Field(&f.DuplicateMode, rule.Required, rule.In("skip", "update", "allow")),
	)
}

func (f StartLeadImport) mapping() map[string]int {
	mapping := map[string]int{
		"first_name": *f.FirstNameColumn,
		"last_name":  *f.LastNameColumn,
	}
	optional := map[string]*int{
		"email":     f.EmailColumn,
		"phone":     f.PhoneColumn,
		"company":   f.CompanyColumn,
		"job_title": f.JobTitleColumn,
		"source":    f.SourceColumn,
	}
	for field, column := range optional {
		if column != nil {
			mapping[field] = *column
		}
	}
	for id, column := range f.CustomFieldColumns {
		if column == nil {
			continue
		}
		definitionID, err := strconv.ParseInt(id, 10, 64)
		if err == nil {
			mapping[actions.LeadImportCustomFieldMappingKey(definitionID)] = *column
		}
	}

	return mapping
}

type readableLeadCSV struct{}

func (readableLeadCSV) Validate(_ context.Context, field validation.Field) error {
	upload, ok := field.Value.(*web.Upload)
	if !ok || upload == nil {
		return nil
	}
	file, err := upload.Open()
	if err != nil {
		return &validation.Failure{Message: "The CSV file could not be opened."}
	}
	defer file.Close()

	if _, err := actions.PreviewLeadCSV(file); err != nil {
		return &validation.Failure{Message: "The file must be a readable CSV with a header row and no oversized rows."}
	}

	return nil
}

type distinctColumns struct {
	form *StartLeadImport
}

func (r distinctColumns) Validate(_ context.Context, _ validation.Field) error {
	used := make(map[int]struct{})
	for _, column := range []*int{
		r.form.FirstNameColumn,
		r.form.LastNameColumn,
		r.form.EmailColumn,
		r.form.PhoneColumn,
		r.form.CompanyColumn,
		r.form.JobTitleColumn,
		r.form.SourceColumn,
	} {
		if column == nil {
			continue
		}
		if _, exists := used[*column]; exists {
			return &validation.Failure{Message: "Each mapped field must use a different CSV column."}
		}
		used[*column] = struct{}{}
	}
	for _, column := range r.form.CustomFieldColumns {
		if column == nil {
			continue
		}
		if _, exists := used[*column]; exists {
			return &validation.Failure{Message: "Each mapped field must use a different CSV column."}
		}
		used[*column] = struct{}{}
	}

	return nil
}

type validCustomFieldColumns struct {
	form *StartLeadImport
}

func (r validCustomFieldColumns) Validate(_ context.Context, _ validation.Field) error {
	definitions := make(map[int64]struct{}, len(r.form.customFieldDefinitions))
	for _, definition := range r.form.customFieldDefinitions {
		definitions[definition.ID] = struct{}{}
	}

	seen := make(map[int64]struct{}, len(r.form.CustomFieldColumns))
	for idText, column := range r.form.CustomFieldColumns {
		id, err := strconv.ParseInt(idText, 10, 64)
		if err != nil || id < 1 {
			return &validation.Failure{Message: "One or more selected custom fields are invalid."}
		}
		if _, exists := definitions[id]; !exists {
			return &validation.Failure{Message: "A selected custom field is unavailable in this workspace."}
		}
		if _, exists := seen[id]; exists {
			return &validation.Failure{Message: "Each custom field can only be mapped once."}
		}
		seen[id] = struct{}{}

		if column != nil && (*column < 0 || *column >= r.form.headerCount) {
			return &validation.Failure{Message: "A custom field mapping refers to a missing CSV column."}
		}
	}

	return nil
}
