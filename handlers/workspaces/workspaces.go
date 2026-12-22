package workspaces

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreWorkspace struct {
	Name string `json:"name"`
}

func (f *StoreWorkspace) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	memberships, err := model.Query[models.WorkspaceMember]().
		With("workspace").
		WhereEq("user_id", user.ID).
		OrderBy("workspace_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	selectedID, _ := r.Session().Value[int64](models.ActiveWorkspaceKey)
	activeWorkspaceID, err := models.WorkspaceIDForUserSelection(r, user.ID, selectedID)
	if err != nil {
		if !errors.Is(err, models.ErrWorkspaceSelectionRequired) {
			return web.Fail(err)
		}
		r.Session().Forget(models.ActiveWorkspaceKey)
		activeWorkspaceID = 0
	} else {
		r.Session().Put(models.ActiveWorkspaceKey, activeWorkspaceID)
	}

	return inertia.Render("Workspaces/Index", inertia.Props{
		"workspaces":        memberships,
		"activeWorkspaceID": activeWorkspaceID,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreWorkspace]()
	if err != nil {
		return web.Fail(err)
	}

	name := strings.TrimSpace(form.Name)
	if name == "" {
		return web.Invalid("name", "Enter a workspace name.")
	}

	workspace, err := actions.CreateWorkspace(r, models.CurrentUser(r).ID, name)
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put(models.ActiveWorkspaceKey, workspace.ID)
	r.Session().Flash("status", "Workspace created.")

	return web.Redirect("/workspaces")
}
