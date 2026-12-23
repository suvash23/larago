package leadarchives

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/leads"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	workspaceID, response := leads.ActiveWorkspace(r)
	if response != nil {
		return response
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	lead, response := leads.FindForWorkspace(r, workspaceID, id)
	if response != nil {
		return response
	}
	if err := auth.Authorize(r, models.ManageLead(&lead)); err != nil {
		return web.Fail(err)
	}

	archived, err := actions.ArchiveLead(r, workspaceID, lead.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !archived {
		return web.Abort(http.StatusNotFound)
	}

	inertia.Flash(r, "toast", "Lead archived.")
	return web.Redirect("/leads")
}
