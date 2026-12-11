package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}

func TestTasksAPIRequiresAuth(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/tasks").AssertUnauthorized()
}

func TestTasksAPICRUD(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"API User"},
		"email":    {"api@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")

	// Create via JSON API
	client.PostJSON("/api/tasks", map[string]any{
		"title": "Build Go REST API",
	}).AssertStatus(http.StatusCreated)

	task, err := db.Table("tasks").WhereEq("title", "Build Go REST API").First[models.Task](client.Context())
	if err != nil {
		t.Fatalf("expected task to be created: %v", err)
	}

	// List via JSON API
	client.GetJSON("/api/tasks").AssertOK()

	// Toggle via JSON API
	client.PatchJSON(fmt.Sprintf("/api/tasks/%d/toggle", task.ID), nil).AssertOK()

	updated, err := db.Table("tasks").Find[models.Task](client.Context(), task.ID)
	if err != nil || !updated.Completed {
		t.Fatalf("expected task to be completed after toggle")
	}

	// Delete via JSON API
	client.DeleteJSON(fmt.Sprintf("/api/tasks/%d", task.ID)).AssertStatus(http.StatusNoContent)
}

func TestTasksAPIValidation(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"API Val User"},
		"email":    {"apival@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")

	client.PostJSON("/api/tasks", map[string]any{
		"title": "aaa",
	}).AssertStatus(http.StatusUnprocessableEntity)

	client.PostJSON("/api/tasks", map[string]any{
		"title": "aaaaa",
	}).AssertStatus(http.StatusUnprocessableEntity)
}
