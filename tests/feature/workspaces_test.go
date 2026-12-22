package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWorkspaceAbilitiesRequireMembershipAndOwnerRole(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	outsider := client.Create(factories.User)

	workspaceID, err := models.WorkspaceIDForUser(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := db.Table("workspaces").Find[models.Workspace](client.Context(), workspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.AddWorkspaceMember(client.Context(), workspace.ID, member.ID, models.WorkspaceRoleMember); err != nil {
		t.Fatal(err)
	}

	if err := auth.AuthorizeFor(client.Context(), &owner, models.ViewWorkspace(&workspace)); err != nil {
		t.Fatalf("workspace owner could not view workspace: %v", err)
	}
	if err := auth.AuthorizeFor(client.Context(), &owner, models.ManageWorkspace(&workspace)); err != nil {
		t.Fatalf("workspace owner could not manage workspace: %v", err)
	}
	if err := auth.AuthorizeFor(client.Context(), &member, models.ViewWorkspace(&workspace)); err != nil {
		t.Fatalf("workspace member could not view workspace: %v", err)
	}
	if err := auth.AuthorizeFor(client.Context(), &member, models.ManageWorkspace(&workspace)); err == nil {
		t.Fatal("expected a member to be denied workspace management")
	}
	if err := auth.AuthorizeFor(client.Context(), &outsider, models.ViewWorkspace(&workspace)); err == nil {
		t.Fatal("expected a non-member to be denied workspace access")
	}
	if _, err := models.WorkspaceIDForUser(client.Context(), member.ID); err == nil {
		t.Fatal("expected workspace lookup to require an explicit selection for multi-workspace users")
	}
}

func TestWorkspaceBackfillMovesExistingLeadsAndImports(t *testing.T) {
	client := tests.New(t)
	placeholderOwner := client.Create(factories.User)
	placeholderWorkspaceID, err := models.WorkspaceIDForUser(client.Context(), placeholderOwner.ID)
	if err != nil {
		t.Fatal(err)
	}

	now := client.Now()
	legacyUser, err := db.Table("users").InsertReturning[models.User](client.Context(), db.Values{
		"name":       "Legacy Owner",
		"email":      "legacy-owner@example.com",
		"password":   "test-hash",
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Table("leads").InsertReturning[models.Lead](client.Context(), db.Values{
		"workspace_id":     placeholderWorkspaceID,
		"user_id":          legacyUser.ID,
		"first_name":       "Ada",
		"last_name":        "Lovelace",
		"email":            "ada@example.com",
		"normalized_email": "ada@example.com",
		"created_at":       now,
		"updated_at":       now,
	}); err != nil {
		t.Fatal(err)
	}
	legacyImport, err := db.Table("lead_imports").InsertReturning[models.LeadImport](client.Context(), db.Values{
		"workspace_id": placeholderWorkspaceID,
		"user_id":      legacyUser.ID,
		"status":       models.LeadImportStatusMapping,
		"file_path":    "lead-imports/legacy.csv",
		"file_name":    "legacy.csv",
		"file_size":    32,
		"created_at":   now,
		"updated_at":   now,
	})
	if err != nil {
		t.Fatal(err)
	}

	workspace, err := actions.BackfillUserWorkspace(client.Context(), legacyUser)
	if err != nil {
		t.Fatal(err)
	}
	if workspace.OwnerUserID != legacyUser.ID {
		t.Fatalf("workspace owner ID = %d, want %d", workspace.OwnerUserID, legacyUser.ID)
	}

	lead, err := db.Table("leads").WhereEq("user_id", legacyUser.ID).First[models.Lead](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if lead.WorkspaceID != workspace.ID {
		t.Fatalf("lead workspace ID = %d, want %d", lead.WorkspaceID, workspace.ID)
	}

	importRecord, err := db.Table("lead_imports").Find[models.LeadImport](client.Context(), legacyImport.ID)
	if err != nil {
		t.Fatal(err)
	}
	if importRecord.WorkspaceID != workspace.ID {
		t.Fatalf("import workspace ID = %d, want %d", importRecord.WorkspaceID, workspace.ID)
	}
}

func TestWorkspaceRetainsDataWhenMemberCreatorIsDeleted(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}

	now := client.Now()
	member, err := db.Table("users").InsertReturning[models.User](client.Context(), db.Values{
		"name":       "Workspace Member",
		"email":      "workspace-member@example.com",
		"password":   "test-hash",
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.AddWorkspaceMember(client.Context(), workspaceID, member.ID, models.WorkspaceRoleMember); err != nil {
		t.Fatal(err)
	}

	if err := db.Table("leads").Insert(client.Context(), db.Values{
		"workspace_id": workspaceID,
		"user_id":      member.ID,
		"first_name":   "Ada",
		"last_name":    "Lovelace",
		"created_at":   now,
		"updated_at":   now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("lead_imports").Insert(client.Context(), db.Values{
		"workspace_id": workspaceID,
		"user_id":      member.ID,
		"status":       models.LeadImportStatusCompleted,
		"file_path":    "lead-imports/member.csv",
		"file_name":    "member.csv",
		"file_size":    32,
		"created_at":   now,
		"updated_at":   now,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Table("users").WhereEq("id", member.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	lead, err := db.Table("leads").WhereEq("workspace_id", workspaceID).First[models.Lead](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if lead.UserID != nil {
		t.Fatalf("deleted member's lead attribution = %d, want nil", *lead.UserID)
	}
	importRecord, err := db.Table("lead_imports").WhereEq("workspace_id", workspaceID).First[models.LeadImport](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if importRecord.UserID != nil {
		t.Fatalf("deleted member's import attribution = %d, want nil", *importRecord.UserID)
	}

	if _, err := db.Table("users").WhereEq("id", owner.ID).Delete(client.Context()); err == nil {
		t.Fatal("expected deleting the workspace owner to be restricted")
	}
}

func TestWorkspaceSelectionIsSessionScopedAndRequiredForMultipleMemberships(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	outsider := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.AddWorkspaceMember(client.Context(), workspaceID, member.ID, models.WorkspaceRoleMember); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).Get("/lead-imports").AssertRedirect("/workspaces")
	client.ActingAs(&member).Get("/workspaces").AssertOK().AssertInertia("Workspaces/Index")
	client.ActingAs(&member).
		Post(fmt.Sprintf("/workspaces/%d/selection", workspaceID), nil).
		AssertRedirect("/app").
		AssertSessionHas(models.ActiveWorkspaceKey, workspaceID)
	client.ActingAs(&member).Get("/lead-imports").AssertOK().AssertInertia("LeadImports/Index")

	client.ActingAs(&outsider).
		Post(fmt.Sprintf("/workspaces/%d/selection", workspaceID), nil).
		AssertNotFound()
}

func TestWorkspaceCreationSelectsNewWorkspace(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.Get("/workspaces").AssertRedirect("/login")
	client.ActingAs(&owner).
		From("/workspaces").
		Post("/workspaces", url.Values{"name": {"   "}}).
		AssertRedirectBackWithErrors("name")

	response := client.ActingAs(&owner).Post("/workspaces", url.Values{"name": {"  Sales Team  "}})
	response.AssertRedirect("/workspaces")

	workspace, err := db.Table("workspaces").
		WhereEq("owner_user_id", owner.ID).
		WhereEq("name", "Sales Team").
		First[models.Workspace](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertSessionHas(models.ActiveWorkspaceKey, workspace.ID)

	membershipCount, err := db.Table("workspace_members").
		WhereEq("workspace_id", workspace.ID).
		WhereEq("user_id", owner.ID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if membershipCount != 1 {
		t.Fatalf("new workspace owner membership count = %d, want 1", membershipCount)
	}
}

func TestWorkspaceOwnersManageExistingMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	candidate := client.Create(factories.User)
	outsider := client.Create(factories.User)
	workspaceID, err := models.WorkspaceIDForUser(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.AddWorkspaceMember(client.Context(), workspaceID, member.ID, models.WorkspaceRoleMember); err != nil {
		t.Fatal(err)
	}
	membersPath := fmt.Sprintf("/workspaces/%d/members", workspaceID)

	client.Get(membersPath).AssertRedirect("/login")
	client.ActingAs(&outsider).Get(membersPath).AssertNotFound()
	client.ActingAs(&member).
		Post(membersPath, url.Values{"email": {candidate.Email}}).
		AssertForbidden()

	client.ActingAs(&owner).
		Post(membersPath, url.Values{"email": {candidate.Email}}).
		AssertRedirect(membersPath)
	client.AssertDatabaseHas("workspace_members", db.Values{
		"workspace_id": workspaceID,
		"user_id":      candidate.ID,
		"role":         models.WorkspaceRoleMember,
	})
	client.ActingAs(&member).Get(membersPath).AssertOK().AssertInertia("Workspaces/Members")

	client.ActingAs(&owner).
		From(membersPath).
		Post(membersPath, url.Values{"email": {candidate.Email}}).
		AssertRedirectBackWithErrors("email")
	client.ActingAs(&owner).
		From(membersPath).
		Post(membersPath, url.Values{"email": {"missing@example.com"}}).
		AssertRedirectBackWithErrors("email")

	client.ActingAs(&owner).
		Delete(fmt.Sprintf("%s/%d", membersPath, candidate.ID)).
		AssertRedirect(membersPath)
	client.AssertDatabaseMissing("workspace_members", db.Values{
		"workspace_id": workspaceID,
		"user_id":      candidate.ID,
	})
	client.ActingAs(&owner).
		Delete(fmt.Sprintf("%s/%d", membersPath, owner.ID)).
		AssertForbidden()
	client.ActingAs(&candidate).Get(membersPath).AssertNotFound()
}
