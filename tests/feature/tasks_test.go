package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTasksIndexRenders(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"test@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	client.Get("/app").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertProp("activities", []models.TaskActivity{})
}

func TestTasksIndexShowsOnlyTheTenMostRecentActivitiesForTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	otherUser := client.Create(factories.User)
	now := client.Now()

	for index := 0; index < 12; index++ {
		err := db.Table("task_activities").Insert(client.Context(), db.Values{
			"user_id":    user.ID,
			"task_id":    int64(index + 1),
			"task_title": fmt.Sprintf("Activity %02d", index),
			"action":     "updated",
			"created_at": now.Add(time.Duration(index) * time.Minute),
		})
		if err != nil {
			t.Fatalf("expected activity to be created: %v", err)
		}
	}

	err := db.Table("task_activities").Insert(client.Context(), db.Values{
		"user_id":    otherUser.ID,
		"task_id":    int64(99),
		"task_title": "Another user's activity",
		"action":     "updated",
		"created_at": now.Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("expected other user's activity to be created: %v", err)
	}

	client.ActingAs(&user).
		Get("/app").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertProp("activities.0.task_title", "Activity 11").
		AssertProp("activities.9.task_title", "Activity 02").
		AssertPropMissing("activities.10")
}

func TestCanCreateToggleAndDeleteTask(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"tasks@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	// Create a task
	client.Post("/tasks", url.Values{
		"title": {"Learn Laravel Go"},
	}).AssertRedirect("/app")

	task, err := db.Table("tasks").WhereEq("title", "Learn Laravel Go").First[models.Task](client.Context())
	if err != nil {
		t.Fatalf("expected task to be created: %v", err)
	}
	if task.Completed {
		t.Fatalf("expected new task to be incomplete")
	}

	// Toggle completion
	client.Patch(fmt.Sprintf("/tasks/%d/toggle", task.ID), nil).AssertRedirect("/app")

	updated, err := db.Table("tasks").Find[models.Task](client.Context(), task.ID)
	if err != nil {
		t.Fatalf("expected task to exist after toggle: %v", err)
	}
	if !updated.Completed {
		t.Fatalf("expected task to be completed after toggle")
	}

	// Delete the task
	client.Delete(fmt.Sprintf("/tasks/%d", task.ID)).AssertRedirect("/app")

	exists, err := db.Table("tasks").WhereEq("id", task.ID).Exists(client.Context())
	if err != nil {
		t.Fatalf("unexpected error checking task existence: %v", err)
	}
	if exists {
		t.Fatalf("expected task to be deleted")
	}
}

func TestTaskDueDateMustBeARealDate(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"due-date@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	client.From("/app").
		Post("/tasks", url.Values{
			"title":    {"Invalid due date task"},
			"due_date": {"2026-02-30"},
		}).
		AssertRedirectBackWithErrors("due_date")
}

func TestTaskCanBeCreatedWithAValidDueDate(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"valid-due-date@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	client.Post("/tasks", url.Values{
		"title":    {"Plan the next release"},
		"due_date": {"2026-12-31"},
	}).AssertRedirect("/app")

	client.AssertDatabaseHas("tasks", db.Values{
		"title":    "Plan the next release",
		"due_date": "2026-12-31",
	})
}

func TestTaskLifecyclePersistsActivityHistory(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"activity@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	client.Post("/tasks", url.Values{
		"title": {"Track release tasks"},
	}).AssertRedirect("/app")

	task, err := db.Table("tasks").
		WhereEq("title", "Track release tasks").
		First[models.Task](client.Context())
	if err != nil {
		t.Fatalf("expected task to be created: %v", err)
	}

	client.Patch(fmt.Sprintf("/tasks/%d", task.ID), url.Values{
		"title":    {"Release testing checklist"},
		"priority": {"medium"},
	}).AssertRedirect("/app")
	client.Patch(fmt.Sprintf("/tasks/%d/toggle", task.ID), nil).AssertRedirect("/app")
	client.Delete(fmt.Sprintf("/tasks/%d", task.ID)).AssertRedirect("/app")

	activities, err := db.Table("task_activities").
		WhereEq("task_id", task.ID).
		OrderBy("id").
		Get[models.TaskActivity](client.Context())
	if err != nil {
		t.Fatalf("expected task activity history: %v", err)
	}

	wantActions := []string{"created", "updated", "completed", "deleted"}
	wantTitles := []string{
		"Track release tasks",
		"Release testing checklist",
		"Release testing checklist",
		"Release testing checklist",
	}
	if len(activities) != len(wantActions) {
		t.Fatalf("got %d activity records, want %d", len(activities), len(wantActions))
	}
	for i, activity := range activities {
		if activity.Action != wantActions[i] || activity.TaskTitle != wantTitles[i] {
			t.Errorf("activity %d = (%q, %q), want (%q, %q)",
				i, activity.Action, activity.TaskTitle, wantActions[i], wantTitles[i])
		}
	}
}

func TestTasksCanBeSortedByPriority(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"sorting@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	client.Post("/tasks", url.Values{
		"title":    {"Low priority task"},
		"priority": {"low"},
	}).AssertRedirect("/app")
	client.Post("/tasks", url.Values{
		"title":    {"High priority task"},
		"priority": {"high"},
	}).AssertRedirect("/app")
	client.Post("/tasks", url.Values{
		"title":    {"Medium priority task"},
		"priority": {"medium"},
	}).AssertRedirect("/app")

	client.Get("/app?sort=priority").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertProp("sort", "priority").
		AssertProp("tasks.0.title", "High priority task").
		AssertProp("tasks.1.title", "Medium priority task").
		AssertProp("tasks.2.title", "Low priority task")
}

func TestUsersCannotMutateAnotherUsersTask(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).
		Post("/tasks", url.Values{
			"title":    {"Owners private task"},
			"priority": {"medium"},
		}).
		AssertRedirect("/app")

	task, err := db.Table("tasks").
		WhereEq("title", "Owners private task").
		First[models.Task](client.Context())
	if err != nil {
		t.Fatalf("expected task to be created: %v", err)
	}

	client.ActingAs(&other).
		Patch(fmt.Sprintf("/tasks/%d", task.ID), url.Values{
			"title":    {"Changed by someone else"},
			"priority": {"high"},
		}).
		AssertNotFound()

	client.ActingAs(&other).
		Patch(fmt.Sprintf("/tasks/%d/toggle", task.ID), nil).
		AssertNotFound()

	client.ActingAs(&other).
		Delete(fmt.Sprintf("/tasks/%d", task.ID)).
		AssertNotFound()

	client.AssertDatabaseHas("tasks", db.Values{
		"id":        task.ID,
		"user_id":   owner.ID,
		"title":     "Owners private task",
		"completed": false,
	})
}
