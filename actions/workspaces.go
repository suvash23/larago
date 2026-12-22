package actions

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func CreateWorkspace(ctx context.Context, ownerID int64, name string) (models.Workspace, error) {
	name = strings.TrimSpace(name)
	if ownerID <= 0 {
		return models.Workspace{}, fmt.Errorf("workspace owner ID must be positive")
	}
	if name == "" || utf8.RuneCountInString(name) > 255 {
		return models.Workspace{}, fmt.Errorf("workspace name must contain 1 to 255 characters")
	}

	return db.TransactionValue(ctx, func(tx context.Context) (models.Workspace, error) {
		return createWorkspace(tx, ownerID, name)
	})
}

func BackfillUserWorkspace(ctx context.Context, user models.User) (models.Workspace, error) {
	workspace, err := createWorkspace(ctx, user.ID, models.DefaultWorkspaceName)
	if err != nil {
		return models.Workspace{}, err
	}

	if _, err := db.Table("leads").
		WhereEq("user_id", user.ID).
		Update(ctx, db.Values{"workspace_id": workspace.ID}); err != nil {
		return models.Workspace{}, fmt.Errorf("assign leads to workspace %d: %w", workspace.ID, err)
	}
	if _, err := db.Table("lead_imports").
		WhereEq("user_id", user.ID).
		Update(ctx, db.Values{"workspace_id": workspace.ID}); err != nil {
		return models.Workspace{}, fmt.Errorf("assign imports to workspace %d: %w", workspace.ID, err)
	}

	return workspace, nil
}

func AddWorkspaceMember(ctx context.Context, workspaceID, userID int64, role string) error {
	if workspaceID <= 0 || userID <= 0 {
		return fmt.Errorf("workspace and user IDs must be positive")
	}
	if role != models.WorkspaceRoleOwner && role != models.WorkspaceRoleMember {
		return fmt.Errorf("invalid workspace role %q", role)
	}

	now := date.Now(ctx)
	member := models.WorkspaceMember{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Role:        role,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := model.Create(ctx, &member); err != nil {
		return fmt.Errorf("add user %d to workspace %d: %w", userID, workspaceID, err)
	}

	return nil
}

func RemoveWorkspaceMember(ctx context.Context, workspaceID, userID int64) (bool, error) {
	if workspaceID <= 0 || userID <= 0 {
		return false, fmt.Errorf("workspace and user IDs must be positive")
	}

	workspaces, err := db.Table("workspaces").
		WhereEq("id", workspaceID).
		Limit(1).
		Get[models.Workspace](ctx)
	if err != nil {
		return false, fmt.Errorf("find workspace %d: %w", workspaceID, err)
	}
	if len(workspaces) == 0 {
		return false, fmt.Errorf("workspace %d does not exist", workspaceID)
	}
	if workspaces[0].OwnerUserID == userID {
		return false, fmt.Errorf("cannot remove workspace owner %d", userID)
	}

	deleted, err := db.Table("workspace_members").
		WhereEq("workspace_id", workspaceID).
		WhereEq("user_id", userID).
		Delete(ctx)
	if err != nil {
		return false, fmt.Errorf("remove user %d from workspace %d: %w", userID, workspaceID, err)
	}

	return deleted > 0, nil
}

func createWorkspace(ctx context.Context, ownerID int64, name string) (models.Workspace, error) {
	now := date.Now(ctx)
	workspace := models.Workspace{
		OwnerUserID: ownerID,
		Name:        name,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := model.Create(ctx, &workspace); err != nil {
		return models.Workspace{}, fmt.Errorf("create workspace: %w", err)
	}

	if err := AddWorkspaceMember(ctx, workspace.ID, ownerID, models.WorkspaceRoleOwner); err != nil {
		return models.Workspace{}, err
	}

	return workspace, nil
}
