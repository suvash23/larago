package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestTasksIndexRenders(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"test@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")

	client.Get("/").AssertOK().AssertInertia("Tasks/Index")
}

func TestCanCreateToggleAndDeleteTask(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"tasks@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")

	// Create a task
	client.Post("/tasks", url.Values{
		"title": {"Learn Laravel Go"},
	}).AssertRedirect("/")

	task, err := db.Table("tasks").WhereEq("title", "Learn Laravel Go").First[models.Task](client.Context())
	if err != nil {
		t.Fatalf("expected task to be created: %v", err)
	}
	if task.Completed {
		t.Fatalf("expected new task to be incomplete")
	}

	// Toggle completion
	client.Patch(fmt.Sprintf("/tasks/%d/toggle", task.ID), nil).AssertRedirect("/")

	updated, err := db.Table("tasks").Find[models.Task](client.Context(), task.ID)
	if err != nil {
		t.Fatalf("expected task to exist after toggle: %v", err)
	}
	if !updated.Completed {
		t.Fatalf("expected task to be completed after toggle")
	}

	// Delete the task
	client.Delete(fmt.Sprintf("/tasks/%d", task.ID)).AssertRedirect("/")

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
	}).AssertRedirect("/")

	client.From("/").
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
	}).AssertRedirect("/")

	client.Post("/tasks", url.Values{
		"title":    {"Plan the next release"},
		"due_date": {"2026-12-31"},
	}).AssertRedirect("/")

	client.AssertDatabaseHas("tasks", db.Values{
		"title":    "Plan the next release",
		"due_date": "2026-12-31",
	})
}

func TestTaskLifecycleQueuesActivityJobs(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"activity@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")
	queued := queuetest.New(client)

	client.Post("/tasks", url.Values{
		"title": {"Track release tasks"},
	}).AssertRedirect("/")

	task, err := db.Table("tasks").
		WhereEq("title", "Track release tasks").
		First[models.Task](client.Context())
	if err != nil {
		t.Fatalf("expected task to be created: %v", err)
	}

	client.Patch(fmt.Sprintf("/tasks/%d/toggle", task.ID), nil).AssertRedirect("/")
	client.Delete(fmt.Sprintf("/tasks/%d", task.ID)).AssertRedirect("/")

	queued.AssertPushedTimes[jobs.LogTaskActivity](3)
	for _, action := range []string{"created", "completed", "deleted"} {
		queued.AssertPushed(func(job queuetest.Job[jobs.LogTaskActivity]) bool {
			return job.Job.TaskID == task.ID &&
				job.Job.Title == task.Title &&
				job.Job.Action == action
		})
	}
}

func TestTasksCanBeSortedByPriority(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"Test User"},
		"email":    {"sorting@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")

	client.Post("/tasks", url.Values{
		"title":    {"Low priority task"},
		"priority": {"low"},
	}).AssertRedirect("/")
	client.Post("/tasks", url.Values{
		"title":    {"High priority task"},
		"priority": {"high"},
	}).AssertRedirect("/")
	client.Post("/tasks", url.Values{
		"title":    {"Medium priority task"},
		"priority": {"medium"},
	}).AssertRedirect("/")

	client.Get("/?sort=priority").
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
		AssertRedirect("/")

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
