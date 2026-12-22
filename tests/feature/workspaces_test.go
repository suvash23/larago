package feature_test

import (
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
