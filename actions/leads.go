package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

var (
	ErrDuplicateLeadEmail = errors.New("a lead with this email already exists in the workspace")
	ErrLeadNotFound       = errors.New("lead not found")
)

type LeadInputError struct {
	Field   string
	Message string
	Cause   error
}

func (e *LeadInputError) Error() string {
	return e.Message
}

func (e *LeadInputError) Unwrap() error {
	return e.Cause
}

type SaveLeadInput struct {
	FirstName        string
	LastName         string
	Email            *string
	Phone            *string
	Company          *string
	JobTitle         *string
	Source           *string
	LifecycleStage   models.LeadLifecycleStage
	CampaignEligible bool
	CustomFields     map[string]string
}

func NormalizeLeadEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func CreateLead(ctx context.Context, workspaceID, userID int64, input SaveLeadInput) (models.Lead, error) {
	return saveLead(ctx, workspaceID, userID, 0, input)
}

func UpdateLead(ctx context.Context, workspaceID, leadID int64, input SaveLeadInput) (models.Lead, error) {
	return saveLead(ctx, workspaceID, 0, leadID, input)
}

func ArchiveLead(ctx context.Context, workspaceID, leadID int64) (bool, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (bool, error) {
		workspaces, err := db.Table("workspaces").
			WhereEq("id", workspaceID).
			LockForUpdate().
			Limit(1).
			Get[models.Workspace](tx)
		if err != nil {
			return false, fmt.Errorf("lock workspace %d before archiving a lead: %w", workspaceID, err)
		}
		if len(workspaces) == 0 {
			return false, fmt.Errorf("workspace %d does not exist", workspaceID)
		}

		now := date.Now(tx)
		updated, err := db.Table("leads").
			WhereEq("workspace_id", workspaceID).
			WhereEq("id", leadID).
			WhereNull("archived_at").
			Update(tx, db.Values{"archived_at": now, "updated_at": now})
		if err != nil {
			return false, fmt.Errorf("archive lead %d in workspace %d: %w", leadID, workspaceID, err)
		}

		return updated > 0, nil
	})
}

func saveLead(ctx context.Context, workspaceID, userID, leadID int64, input SaveLeadInput) (models.Lead, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (models.Lead, error) {
		workspaces, err := db.Table("workspaces").
			WhereEq("id", workspaceID).
			LockForUpdate().
			Limit(1).
			Get[models.Workspace](tx)
		if err != nil {
			return models.Lead{}, fmt.Errorf("lock workspace %d before saving a lead: %w", workspaceID, err)
		}
		if len(workspaces) == 0 {
			return models.Lead{}, fmt.Errorf("workspace %d does not exist", workspaceID)
		}

		var existing models.Lead
		if leadID != 0 {
			leads, err := db.Table("leads").
				WhereEq("workspace_id", workspaceID).
				WhereEq("id", leadID).
				WhereNull("archived_at").
				LockForUpdate().
				Limit(1).
				Get[models.Lead](tx)
			if err != nil {
				return models.Lead{}, fmt.Errorf("lock lead %d in workspace %d: %w", leadID, workspaceID, err)
			}
			if len(leads) == 0 {
				return models.Lead{}, ErrLeadNotFound
			}
			existing = leads[0]
		}

		definitions, err := db.Table("custom_field_definitions").
			WhereEq("workspace_id", workspaceID).
			OrderBy("id").
			Get[models.CustomFieldDefinition](tx)
		if err != nil {
			return models.Lead{}, fmt.Errorf("load custom fields for workspace %d: %w", workspaceID, err)
		}

		customValues, err := leadCustomValues(input.CustomFields, definitions)
		if err != nil {
			return models.Lead{}, err
		}

		email, normalizedEmail := leadEmail(input.Email)
		if normalizedEmail != nil {
			duplicates := db.Table("leads").
				WhereEq("workspace_id", workspaceID).
				WhereEq("normalized_email", *normalizedEmail).
				WhereNull("archived_at")
			if leadID != 0 {
				duplicates = duplicates.WhereNe("id", leadID)
			}

			matchingLeads, err := duplicates.LockForUpdate().Limit(1).Get[models.Lead](tx)
			if err != nil {
				return models.Lead{}, fmt.Errorf("check lead email uniqueness in workspace %d: %w", workspaceID, err)
			}
			if len(matchingLeads) > 0 {
				return models.Lead{}, &LeadInputError{
					Field:   "email",
					Message: ErrDuplicateLeadEmail.Error(),
					Cause:   ErrDuplicateLeadEmail,
				}
			}
		}

		now := date.Now(tx)
		values := db.Values{
			"first_name":        strings.TrimSpace(input.FirstName),
			"last_name":         strings.TrimSpace(input.LastName),
			"email":             email,
			"normalized_email":  normalizedEmail,
			"phone":             nullableTrimmed(input.Phone),
			"company":           nullableTrimmed(input.Company),
			"job_title":         nullableTrimmed(input.JobTitle),
			"source":            nullableTrimmed(input.Source),
			"lifecycle_stage":   input.LifecycleStage,
			"campaign_eligible": input.CampaignEligible,
			"updated_at":        now,
		}

		var lead models.Lead
		if leadID == 0 {
			values["workspace_id"] = workspaceID
			values["user_id"] = userID
			values["created_at"] = now
			lead, err = db.Table("leads").InsertReturning[models.Lead](tx, values)
		} else {
			lead, err = db.Table("leads").
				WhereEq("workspace_id", workspaceID).
				WhereEq("id", existing.ID).
				UpdateReturning[models.Lead](tx, values)
		}
		if err != nil {
			return models.Lead{}, fmt.Errorf("save lead in workspace %d: %w", workspaceID, err)
		}

		if _, err := db.Table("lead_custom_values").
			WhereEq("workspace_id", workspaceID).
			WhereEq("lead_id", lead.ID).
			Delete(tx); err != nil {
			return models.Lead{}, fmt.Errorf("replace custom values for lead %d: %w", lead.ID, err)
		}

		if len(customValues) > 0 {
			rows := make([]db.Values, 0, len(customValues))
			for _, definition := range definitions {
				value, exists := customValues[definition.ID]
				if !exists {
					continue
				}
				rows = append(rows, db.Values{
					"workspace_id":               workspaceID,
					"lead_id":                    lead.ID,
					"custom_field_definition_id": definition.ID,
					"value":                      db.NewJSON[any](value),
					"created_at":                 now,
					"updated_at":                 now,
				})
			}
			if err := db.Table("lead_custom_values").Insert(tx, rows...); err != nil {
				return models.Lead{}, fmt.Errorf("save custom values for lead %d: %w", lead.ID, err)
			}
		}

		return lead, nil
	})
}

func leadEmail(email *string) (*string, *string) {
	if email == nil {
		return nil, nil
	}

	display := strings.TrimSpace(*email)
	if display == "" {
		return nil, nil
	}

	normalized := NormalizeLeadEmail(display)
	return &display, &normalized
}

func nullableTrimmed(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func leadCustomValues(input map[string]string, definitions []models.CustomFieldDefinition) (map[int64]any, error) {
	definitionsByKey := make(map[string]models.CustomFieldDefinition, len(definitions))
	for _, definition := range definitions {
		definitionsByKey[definition.Key] = definition
	}
	for key := range input {
		if _, exists := definitionsByKey[key]; !exists {
			return nil, &LeadInputError{
				Field:   "custom_fields",
				Message: "A custom field is no longer available. Reload the form and try again.",
			}
		}
	}

	values := make(map[int64]any, len(input))
	for _, definition := range definitions {
		raw, exists := input[definition.Key]
		if !exists || strings.TrimSpace(raw) == "" {
			continue
		}

		value, err := parseLeadCustomValue(definition, strings.TrimSpace(raw))
		if err != nil {
			return nil, err
		}
		values[definition.ID] = value
	}

	return values, nil
}

func parseLeadCustomValue(definition models.CustomFieldDefinition, raw string) (any, error) {
	invalid := func() (any, error) {
		return nil, &LeadInputError{
			Field:   "custom_fields." + definition.Key,
			Message: fmt.Sprintf("Enter a valid %s value for %s.", definition.FieldType, definition.Label),
		}
	}

	switch definition.FieldType {
	case models.CustomFieldTypeText:
		if utf8.RuneCountInString(raw) > 255 {
			return nil, &LeadInputError{
				Field:   "custom_fields." + definition.Key,
				Message: fmt.Sprintf("%s must be 255 characters or fewer.", definition.Label),
			}
		}
		return raw, nil
	case models.CustomFieldTypeNumber:
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return invalid()
		}
		return value, nil
	case models.CustomFieldTypeDate:
		if _, err := time.Parse("2006-01-02", raw); err != nil {
			return invalid()
		}
		return raw, nil
	case models.CustomFieldTypeBoolean:
		if raw != "true" && raw != "false" {
			return invalid()
		}
		return raw == "true", nil
	default:
		return nil, fmt.Errorf("custom field %q has unsupported type %q", definition.Key, definition.FieldType)
	}
}
