package models

import (
	"time"

	"go.laravel.com/db"
)

type CustomFieldType string

const (
	CustomFieldTypeText    CustomFieldType = "text"
	CustomFieldTypeNumber  CustomFieldType = "number"
	CustomFieldTypeDate    CustomFieldType = "date"
	CustomFieldTypeBoolean CustomFieldType = "boolean"
)

const (
	LeadConsentChannelEmail = "email"

	LeadConsentActionGranted   = "granted"
	LeadConsentActionWithdrawn = "withdrawn"

	LeadSuppressionActionSuppressed = "suppressed"
	LeadSuppressionActionReleased   = "released"

	LeadSuppressionReasonUnsubscribe = "unsubscribe"
	LeadSuppressionReasonHardBounce  = "hard_bounce"
	LeadSuppressionReasonComplaint   = "complaint"
	LeadSuppressionReasonManual      = "manual"
	LeadSuppressionReasonOther       = "other"
)

type CustomFieldDefinition struct {
	ID          int64           `json:"id"`
	WorkspaceID int64           `json:"workspace_id"`
	Key         string          `json:"key"`
	Label       string          `json:"label"`
	FieldType   CustomFieldType `json:"field_type"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Workspace *Workspace        `json:"workspace,omitzero" model:"belongs_to"`
	Values    []LeadCustomValue `json:"values,omitzero" model:"has_many"`
}

type LeadCustomValue struct {
	ID                      int64        `json:"id"`
	WorkspaceID             int64        `json:"workspace_id"`
	LeadID                  int64        `json:"lead_id"`
	CustomFieldDefinitionID int64        `json:"custom_field_definition_id"`
	Value                   db.JSON[any] `json:"value"`
	CreatedAt               time.Time    `json:"created_at"`
	UpdatedAt               time.Time    `json:"updated_at"`

	Workspace  *Workspace             `json:"workspace,omitzero" model:"belongs_to"`
	Lead       *Lead                  `json:"lead,omitzero" model:"belongs_to"`
	Definition *CustomFieldDefinition `json:"definition,omitzero" model:"belongs_to,foreign_key=custom_field_definition_id"`
}

type LeadConsentEvent struct {
	ID              int64     `json:"id"`
	WorkspaceID     int64     `json:"workspace_id"`
	LeadID          int64     `json:"lead_id"`
	Channel         string    `json:"channel"`
	Action          string    `json:"action"`
	Source          string    `json:"source"`
	Evidence        *string   `json:"evidence"`
	OccurredAt      time.Time `json:"occurred_at" db:",default"`
	CreatedByUserID *int64    `json:"created_by_user_id"`
	CreatedAt       time.Time `json:"created_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	Lead      *Lead      `json:"lead,omitzero" model:"belongs_to"`
	CreatedBy *User      `json:"created_by,omitzero" model:"belongs_to,foreign_key=created_by_user_id"`
}

type LeadSuppressionEvent struct {
	ID              int64     `json:"id"`
	WorkspaceID     int64     `json:"workspace_id"`
	LeadID          int64     `json:"lead_id"`
	Channel         string    `json:"channel"`
	Reason          string    `json:"reason"`
	Action          string    `json:"action"`
	Source          *string   `json:"source"`
	Evidence        *string   `json:"evidence"`
	OccurredAt      time.Time `json:"occurred_at" db:",default"`
	CreatedByUserID *int64    `json:"created_by_user_id"`
	CreatedAt       time.Time `json:"created_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	Lead      *Lead      `json:"lead,omitzero" model:"belongs_to"`
	CreatedBy *User      `json:"created_by,omitzero" model:"belongs_to,foreign_key=created_by_user_id"`
}
