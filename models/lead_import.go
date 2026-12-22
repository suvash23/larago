package models

import (
	"time"

	"go.laravel.com/db"
)

const (
	LeadImportStatusMapping    = "mapping"
	LeadImportStatusQueued     = "queued"
	LeadImportStatusProcessing = "processing"
	LeadImportStatusCompleted  = "completed"
	LeadImportStatusFailed     = "failed"
	LeadImportStatusCancelled  = "cancelled"

	LeadImportDuplicateSkip   = "skip"
	LeadImportDuplicateUpdate = "update"
	LeadImportDuplicateAllow  = "allow"
)

type LeadImport struct {
	ID            int64                   `json:"id"`
	WorkspaceID   int64                   `json:"workspace_id"`
	UserID        *int64                  `json:"user_id"`
	Status        string                  `json:"status"`
	FilePath      string                  `json:"-"`
	FileName      string                  `json:"file_name"`
	FileSize      int64                   `json:"file_size"`
	Headers       db.JSON[[]string]       `json:"headers"`
	PreviewRows   db.JSON[[][]string]     `json:"preview_rows"`
	Mapping       db.JSON[map[string]int] `json:"mapping"`
	DuplicateMode string                  `json:"duplicate_mode"`
	ByteOffset    int64                   `json:"byte_offset"`
	ProcessedRows int64                   `json:"processed_rows"`
	InsertedCount int64                   `json:"inserted_count"`
	UpdatedCount  int64                   `json:"updated_count"`
	SkippedCount  int64                   `json:"skipped_count"`
	FailedCount   int64                   `json:"failed_count"`
	ErrorMessage  *string                 `json:"error_message"`
	QueuedAt      *time.Time              `json:"queued_at"`
	StartedAt     *time.Time              `json:"started_at"`
	FinishedAt    *time.Time              `json:"finished_at"`
	CancelledAt   *time.Time              `json:"cancelled_at"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`

	User      *User      `json:"user,omitzero" model:"belongs_to"`
	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
}
