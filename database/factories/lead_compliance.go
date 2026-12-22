package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var CustomFieldDefinition = factory.New(func(fake *factory.Faker) models.CustomFieldDefinition {
	label := fake.Word()

	return models.CustomFieldDefinition{
		Key:       label,
		Label:     label,
		FieldType: models.CustomFieldTypeText,
	}
}).For("workspace", Workspace)

var LeadCustomValue = factory.New(func(_ *factory.Faker) models.LeadCustomValue {
	return models.LeadCustomValue{
		Value: db.NewJSON[any]("Example"),
	}
}).For("workspace", Workspace)

var LeadConsentEvent = factory.New(func(_ *factory.Faker) models.LeadConsentEvent {
	return models.LeadConsentEvent{
		Channel:  models.LeadConsentChannelEmail,
		Action:   models.LeadConsentActionGranted,
		Source:   "manual",
		Evidence: new("User confirmed consent"),
	}
}).For("workspace", Workspace)

var LeadSuppressionEvent = factory.New(func(_ *factory.Faker) models.LeadSuppressionEvent {
	return models.LeadSuppressionEvent{
		Channel:  models.LeadConsentChannelEmail,
		Reason:   models.LeadSuppressionReasonManual,
		Action:   models.LeadSuppressionActionSuppressed,
		Source:   new("manual"),
		Evidence: new("Manually suppressed"),
	}
}).For("workspace", Workspace)
