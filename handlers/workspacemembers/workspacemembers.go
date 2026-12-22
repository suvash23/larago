package workspacemembers

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreMember struct {
	Email string `json:"email"`
}

func (f *StoreMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	workspace, response := workspaceFromRoute(r)
	if response != nil {
		return response
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.WorkspaceMember]().
		With("user").
		WhereEq("workspace_id", workspace.ID).
		OrderBy("role").
		OrderBy("user_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	canManage, err := auth.Can(r, models.ManageWorkspace(&workspace))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workspaces/Members", inertia.Props{
		"workspace": workspace,
		"members":   members,
		"canManage": canManage,
	})
}

func Store(r *web.Request) *web.Response {
	workspace, response := workspaceFromRoute(r)
	if response != nil {
		return response
	}
	if err := auth.Authorize(r, models.ManageWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreMember]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	users, err := db.Table("users").
		WhereEq("email", email).
		Limit(1).
		Get[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(users) == 0 {
		return web.Invalid("email", "No existing account was found with this email.")
	}

	count, err := db.Table("workspace_members").
		WhereEq("workspace_id", workspace.ID).
		WhereEq("user_id", users[0].ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count > 0 {
		return web.Invalid("email", "This account is already a workspace member.")
	}

	if err := actions.AddWorkspaceMember(r, workspace.ID, users[0].ID, models.WorkspaceRoleMember); err != nil {
		return web.Fail(err)
	}
	r.Session().Flash("status", "Workspace member added.")

	return web.Redirect(fmt.Sprintf("/workspaces/%d/members", workspace.ID))
}

func Destroy(r *web.Request) *web.Response {
	workspace, response := workspaceFromRoute(r)
	if response != nil {
		return response
	}
	if err := auth.Authorize(r, models.ManageWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	userID, err := r.PathInt("userID")
	if err != nil || userID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if userID == workspace.OwnerUserID {
		return web.Abort(http.StatusForbidden)
	}

	removed, err := actions.RemoveWorkspaceMember(r, workspace.ID, userID)
	if err != nil {
		return web.Fail(err)
	}
	if !removed {
		return web.Abort(http.StatusNotFound)
	}
	r.Session().Flash("status", "Workspace member removed.")

	return web.Redirect(fmt.Sprintf("/workspaces/%d/members", workspace.ID))
}

func workspaceFromRoute(r *web.Request) (models.Workspace, *web.Response) {
	workspaceID, err := r.PathInt("id")
	if err != nil || workspaceID <= 0 {
		return models.Workspace{}, web.Abort(http.StatusNotFound)
	}

	workspaces, err := db.Table("workspaces").
		WhereEq("id", workspaceID).
		Limit(1).
		Get[models.Workspace](r)
	if err != nil {
		return models.Workspace{}, web.Fail(err)
	}
	if len(workspaces) == 0 {
		return models.Workspace{}, web.Abort(http.StatusNotFound)
	}

	return workspaces[0], nil
}
