package leadimports

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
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
	FirstNameColumn *int   `json:"first_name_column"`
	LastNameColumn  *int   `json:"last_name_column"`
	EmailColumn     *int   `json:"email_column"`
	PhoneColumn     *int   `json:"phone_column"`
	CompanyColumn   *int   `json:"company_column"`
	JobTitleColumn  *int   `json:"job_title_column"`
	DuplicateMode   string `json:"duplicate_mode"`
	headerCount     int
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
	}
	for field, column := range optional {
		if column != nil {
			mapping[field] = *column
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
	} {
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
