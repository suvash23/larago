package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

const (
	DefaultWorkspaceName = "My Workspace"
	WorkspaceRoleOwner   = "owner"
	WorkspaceRoleMember  = "member"
)

type Workspace struct {
	ID          int64     `json:"id"`
	OwnerUserID int64     `json:"owner_user_id"`
	Name        string    `json:"name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Owner       *User             `json:"owner,omitzero" model:"belongs_to,foreign_key=owner_user_id"`
	Members     []WorkspaceMember `json:"members,omitzero" model:"has_many"`
	Leads       []Lead            `json:"leads,omitzero" model:"has_many"`
	LeadImports []LeadImport      `json:"lead_imports,omitzero" model:"has_many"`
}

type WorkspaceMember struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	UserID      int64     `json:"user_id"`
	Role        string    `json:"role" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	User      *User      `json:"user,omitzero" model:"belongs_to"`
}

func WorkspaceIDForUser(ctx context.Context, userID int64) (int64, error) {
	memberships, err := db.Table("workspace_members").
		WhereEq("user_id", userID).
		OrderBy("workspace_id").
		Limit(2).
		Get[WorkspaceMember](ctx)
	if err != nil {
		return 0, fmt.Errorf("find workspaces for user %d: %w", userID, err)
	}
	if len(memberships) == 0 {
		return 0, fmt.Errorf("user %d has no workspace membership", userID)
	}
	if len(memberships) > 1 {
		return 0, fmt.Errorf("user %d has multiple workspaces and needs an active selection", userID)
	}

	return memberships[0].WorkspaceID, nil
}

func ViewWorkspace(workspace *Workspace) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		_, exists, err := workspaceMember(ctx, workspace.ID, user.ID)
		if err != nil {
			return err
		}
		if !exists {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func ManageWorkspace(workspace *Workspace) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		member, exists, err := workspaceMember(ctx, workspace.ID, user.ID)
		if err != nil {
			return err
		}
		if !exists {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(member.Role == WorkspaceRoleOwner && workspace.OwnerUserID == user.ID)
	}
}

func workspaceMember(ctx context.Context, workspaceID, userID int64) (WorkspaceMember, bool, error) {
	memberships, err := db.Table("workspace_members").
		WhereEq("workspace_id", workspaceID).
		WhereEq("user_id", userID).
		Limit(1).
		Get[WorkspaceMember](ctx)
	if err != nil {
		return WorkspaceMember{}, false, fmt.Errorf("find membership for user %d in workspace %d: %w", userID, workspaceID, err)
	}
	if len(memberships) == 0 {
		return WorkspaceMember{}, false, nil
	}

	return memberships[0], true, nil
}
