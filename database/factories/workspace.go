package factories

import (
	"context"

	"go.laravel.com/factory"

	"app/actions"
	"app/models"
)

var Workspace = factory.New(func(_ *factory.Faker) models.Workspace {
	return models.Workspace{Name: models.DefaultWorkspaceName}
}).
	For("owner", User).
	AfterCreating(func(ctx context.Context, workspace *models.Workspace) error {
		return actions.AddWorkspaceMember(ctx, workspace.ID, workspace.OwnerUserID, models.WorkspaceRoleOwner)
	})

var WorkspaceMember = factory.New(func(_ *factory.Faker) models.WorkspaceMember {
	return models.WorkspaceMember{Role: models.WorkspaceRoleMember}
}).For("workspace", Workspace).For("user", User)
