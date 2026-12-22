package models

import (
	"time"
)

type Lead struct {
	ID              int64     `json:"id"`
	WorkspaceID     int64     `json:"workspace_id"`
	UserID          *int64    `json:"user_id"`
	FirstName       string    `json:"first_name"`
	LastName        string    `json:"last_name"`
	Email           *string   `json:"email"`
	NormalizedEmail *string   `json:"normalized_email"`
	Phone           *string   `json:"phone"`
	Company         *string   `json:"company"`
	JobTitle        *string   `json:"job_title"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	User      *User      `json:"user,omitzero" model:"belongs_to"`
	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
}
