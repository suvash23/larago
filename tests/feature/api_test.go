package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

func useAPIToken(t *testing.T, client *laraveltest.Client, email, token string) {
	user, err := db.Table("users").WhereEq("email", email).First[models.User](client.Context())
	if err != nil {
		t.Fatalf("expected API user to exist: %v", err)
	}
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])
	_, err = db.Table("users").WhereEq("id", user.ID).Update(client.Context(), db.Values{
		"api_token_hash": tokenHash,
	})
	if err != nil {
		t.Fatalf("expected API token to be stored: %v", err)
	}
}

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
	}).AssertRedirect("/app")

	const token = "larago-api-test-token"
	useAPIToken(t, client, "api@example.com", token)
	client = client.WithToken(token)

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

	// Update via JSON API
	client.PatchJSON(fmt.Sprintf("/api/tasks/%d", task.ID), map[string]any{
		"title": "Build a Go REST API",
	}).AssertOK()

	// Toggle via JSON API
	client.PatchJSON(fmt.Sprintf("/api/tasks/%d/toggle", task.ID), nil).AssertOK()

	updated, err := db.Table("tasks").Find[models.Task](client.Context(), task.ID)
	if err != nil || !updated.Completed {
		t.Fatalf("expected task to be completed after toggle")
	}

	// Delete via JSON API
	client.DeleteJSON(fmt.Sprintf("/api/tasks/%d", task.ID)).AssertStatus(http.StatusNoContent)

	client.AssertDatabaseCount("task_activities", 4)
}

func TestTasksAPIValidation(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"API Val User"},
		"email":    {"apival@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	const token = "larago-api-validation-token"
	useAPIToken(t, client, "apival@example.com", token)
	client = client.WithToken(token)

	client.PostJSON("/api/tasks", map[string]any{
		"title": "aaa",
	}).AssertStatus(http.StatusUnprocessableEntity)

	client.PostJSON("/api/tasks", map[string]any{
		"title": "aaaaa",
	}).AssertStatus(http.StatusUnprocessableEntity)
}

func TestAPILoginIssuesAWorkingToken(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"API Login User"},
		"email":    {"login@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	client.PostJSON("/api/login", map[string]any{
		"email":    "login@example.com",
		"password": "secret123",
	}).AssertOK()

	user, err := db.Table("users").WhereEq("email", "login@example.com").First[models.User](client.Context())
	if err != nil {
		t.Fatalf("expected login user to exist: %v", err)
	}
	if user.APITokenHash == nil {
		t.Fatalf("expected API login to store a token hash")
	}
}

func TestAPILoginRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/login", map[string]any{
		"email":    "missing@example.com",
		"password": "wrong",
	}).AssertUnauthorized()
}

func TestAPILoginIsRateLimited(t *testing.T) {
	client := tests.New(t)

	for range 5 {
		client.PostJSON("/api/login", map[string]any{
			"email":    "missing@example.com",
			"password": "wrong",
		}).AssertUnauthorized()
	}

	client.PostJSON("/api/login", map[string]any{
		"email":    "missing@example.com",
		"password": "wrong",
	}).AssertTooManyRequests()
}

func TestTasksAPIIsRateLimited(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":     {"API Rate User"},
		"email":    {"rate@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	const token = "larago-api-rate-token"
	useAPIToken(t, client, "rate@example.com", token)
	client = client.WithToken(token)

	for range 60 {
		client.GetJSON("/api/tasks").AssertOK()
	}

	client.GetJSON("/api/tasks").
		AssertTooManyRequests().
		AssertHeader("X-RateLimit-Remaining", "0")

	client.Travel(2 * time.Minute)
	client.GetJSON("/api/tasks").AssertOK()
}
