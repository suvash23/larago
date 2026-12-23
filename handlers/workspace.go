package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

func ActiveWorkspaceID(r *web.Request) (int64, error) {
	selectedID, _ := r.Session().Value[int64](models.ActiveWorkspaceKey)
	workspaceID, err := models.WorkspaceIDForUserSelection(r, models.CurrentUser(r).ID, selectedID)
	if err != nil {
		if errors.Is(err, models.ErrWorkspaceSelectionRequired) {
			r.Session().Forget(models.ActiveWorkspaceKey)
		}
		return 0, err
	}

	r.Session().Put(models.ActiveWorkspaceKey, workspaceID)
	return workspaceID, nil
}

func WorkspaceFailure(r *web.Request, message string, err error) *web.Response {
	if errors.Is(err, models.ErrWorkspaceSelectionRequired) {
		return web.Redirect("/workspaces")
	}

	slog.ErrorContext(r.Context(), message, "error", err)
	return web.Abort(http.StatusInternalServerError)
}
