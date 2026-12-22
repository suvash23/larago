package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/actions"
	"app/models"
)

func createWorkspacesAndMembersTables(ctx context.Context) error {
	if err := schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_user_id").References("users").RestrictOnDelete()
		table.String("name")
		table.Timestamps()
		table.Index("owner_user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "workspace_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role").Default(models.WorkspaceRoleMember)
		table.Timestamps()
		table.Unique("workspace_id", "user_id")
		table.Index("user_id", "workspace_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "leads", func(table *schema.Blueprint) {
		table.ForeignID("workspace_id").Nullable().References("workspaces").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "lead_imports", func(table *schema.Blueprint) {
		table.ForeignID("workspace_id").Nullable().References("workspaces").CascadeOnDelete()
	}); err != nil {
		return err
	}

	for user, err := range db.Table("users").OrderBy("id").LazyByID[models.User](ctx, 500, "id") {
		if err != nil {
			return fmt.Errorf("load users for workspace backfill: %w", err)
		}

		_, err := actions.BackfillUserWorkspace(ctx, user)
		if err != nil {
			return fmt.Errorf("create initial workspace for user %d: %w", user.ID, err)
		}
	}

	if err := schema.Alter(ctx, "leads", func(table *schema.Blueprint) {
		table.BigInteger("workspace_id").Change()
		table.DropIndex("leads_user_id_normalized_email_id_index")
		table.DropIndex("leads_user_id_created_at_index")
		table.Index("workspace_id", "normalized_email", "id")
		table.Index("workspace_id", "created_at")
		table.DropForeign("leads_user_id_foreign")
		table.BigInteger("user_id").Nullable().Change()
		table.Foreign("user_id").References("users").NullOnDelete()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "lead_imports", func(table *schema.Blueprint) {
		table.BigInteger("workspace_id").Change()
		table.DropIndex("lead_imports_user_id_created_at_index")
		table.Index("workspace_id", "created_at")
		table.DropForeign("lead_imports_user_id_foreign")
		table.BigInteger("user_id").Nullable().Change()
		table.Foreign("user_id").References("users").NullOnDelete()
	})
}
