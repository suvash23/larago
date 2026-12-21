package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/events"
	"app/listeners"
	"app/models"
	"app/tests"
)

func TestRecordTaskActivityPersistsEventDetails(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	event := events.TaskUpdated{
		UserID:    user.ID,
		TaskID:    42,
		TaskTitle: "Prepare release notes",
		Action:    "deleted",
	}

	if err := listeners.RecordTaskActivity(client.Context(), event); err != nil {
		t.Fatalf("expected activity listener to succeed: %v", err)
	}

	activity, err := db.Table("task_activities").
		WhereEq("task_id", event.TaskID).
		First[models.TaskActivity](client.Context())
	if err != nil {
		t.Fatalf("expected activity record: %v", err)
	}

	if activity.UserID != event.UserID ||
		activity.TaskTitle != event.TaskTitle ||
		activity.Action != event.Action ||
		activity.CreatedAt.IsZero() {
		t.Errorf("activity = %+v, want event details and a creation timestamp", activity)
	}
}
