package workspaceselections

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	workspaceID, err := r.PathInt("id")
	if err != nil || workspaceID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	workspaces, err := db.Table("workspaces").
		WhereEq("id", workspaceID).
		Limit(1).
		Get[models.Workspace](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(workspaces) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspaces[0])); err != nil {
		return web.Fail(err)
	}

	r.Session().Put(models.ActiveWorkspaceKey, workspaceID)
	r.Session().Flash("status", "Active workspace changed.")

	return web.Redirect("/app")
}
