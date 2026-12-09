package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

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
