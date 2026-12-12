package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestUnauthenticatedUserIsRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
}

func TestUserCanRegisterAndLogout(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":     {"Alice"},
		"email":    {"alice@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")

	exists, err := db.Table("users").WhereEq("email", "alice@example.com").Exists(client.Context())
	if err != nil || !exists {
		t.Fatalf("expected user to be created in database")
	}

	client.Get("/").AssertOK().AssertInertia("Tasks/Index")

	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/").AssertRedirect("/login")
}

func TestUserCanLogin(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":     {"Bob"},
		"email":    {"bob@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email":    {"bob@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/")

	user, err := db.Table("users").WhereEq("email", "bob@example.com").First[models.User](client.Context())
	if err != nil || user.Name != "Bob" {
		t.Fatalf("expected Bob to be logged in")
	}
}
