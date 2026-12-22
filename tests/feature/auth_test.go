package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestPublicHomepageAndProtectedAppRoutes(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
	client.Get("/app").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
}

func TestUserCanRegisterAndLogout(t *testing.T) {
	client := tests.New(t)

	registration := client.Post("/register", url.Values{
		"name":     {"Alice"},
		"email":    {"alice@example.com"},
		"password": {"secret123"},
	})
	registration.AssertRedirect("/app")

	exists, err := db.Table("users").WhereEq("email", "alice@example.com").Exists(client.Context())
	if err != nil || !exists {
		t.Fatalf("expected user to be created in database")
	}

	user, err := db.Table("users").WhereEq("email", "alice@example.com").First[models.User](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := db.Table("workspaces").Find[models.Workspace](client.Context(), workspaceID)
	if err != nil || workspace.OwnerUserID != user.ID {
		t.Fatalf("expected registered user to own their initial workspace: workspace=%+v err=%v", workspace, err)
	}
	registration.AssertSessionHas(models.ActiveWorkspaceKey, workspaceID)

	client.Get("/app").AssertOK().AssertInertia("Tasks/Index")

	client.Post("/logout", nil).AssertRedirect("/login").AssertSessionMissing(models.ActiveWorkspaceKey)
	client.Get("/app").AssertRedirect("/login")
	client.Get("/").AssertOK().AssertInertia("Welcome")
}

func TestUserCanLogin(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":     {"Bob"},
		"email":    {"bob@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email":    {"bob@example.com"},
		"password": {"secret123"},
	}).AssertRedirect("/app")

	user, err := db.Table("users").WhereEq("email", "bob@example.com").First[models.User](client.Context())
	if err != nil || user.Name != "Bob" {
		t.Fatalf("expected Bob to be logged in")
	}
}
