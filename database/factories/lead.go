package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Lead = factory.New(func(fake *factory.Faker) models.Lead {
	return models.Lead{
		FirstName:      fake.Name(),
		LastName:       fake.Name(),
		Email:          new(fake.Unique().Email()),
		LifecycleStage: models.LeadLifecycleStageNew,
	}
}).For("workspace", Workspace)

var LeadImport = factory.New(func(_ *factory.Faker) models.LeadImport {
	return models.LeadImport{
		Status:        models.LeadImportStatusMapping,
		FilePath:      "lead-imports/test.csv",
		FileName:      "leads.csv",
		FileSize:      32,
		Headers:       db.NewJSON([]string{"first_name", "last_name"}),
		PreviewRows:   db.NewJSON([][]string{}),
		Mapping:       db.NewJSON(map[string]int{}),
		DuplicateMode: models.LeadImportDuplicateSkip,
	}
}).For("workspace", Workspace)

var LeadImportError = factory.New(func(_ *factory.Faker) models.LeadImportError {
	return models.LeadImportError{
		RowNumber: 2,
		Message:   "The first name is required.",
	}
}).For("import", LeadImport)
