package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authHandler "app/handlers/auth"
	"app/handlers/leadarchives"
	"app/handlers/leadimports"
	"app/handlers/leads"
	"app/handlers/tasks"
	"app/handlers/welcome"
	"app/handlers/workspacemembers"
	"app/handlers/workspaces"
	"app/handlers/workspaceselections"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/login", authHandler.ShowLogin).Name("login")
	route.Post("/login", authHandler.Login)
	route.Get("/register", authHandler.ShowRegister)
	route.Post("/register", authHandler.Register)
	route.Post("/logout", authHandler.Logout)

	route.Middleware(auth.Authenticate{}).Group(func(r *routing.Router) {
		r.Get("/app", tasks.Index)
		r.Post("/tasks", tasks.Store)
		r.Patch("/tasks/{id}", tasks.Update)
		r.Patch("/tasks/{id}/toggle", tasks.Toggle)
		r.Delete("/tasks/{id}", tasks.Destroy)

		r.Get("/workspaces", workspaces.Index)
		r.Post("/workspaces", workspaces.Store)
		r.Post("/workspaces/{id}/selection", workspaceselections.Store)
		r.Get("/workspaces/{id}/members", workspacemembers.Index)
		r.Post("/workspaces/{id}/members", workspacemembers.Store)
		r.Delete("/workspaces/{id}/members/{userID}", workspacemembers.Destroy)

		r.Get("/lead-imports", leadimports.Index)
		r.Get("/lead-imports/create", leadimports.Create)
		r.Post("/lead-imports", leadimports.Store).
			Limits(web.Limits{Uploads: leadimports.MaxUploadRequestSize}).
			Timeout(15 * time.Minute)
		r.Get("/lead-imports/{id}/mapping", leadimports.Edit)
		r.Post("/lead-imports/{id}/start", leadimports.Start)
		r.Post("/lead-imports/{id}/cancel", leadimports.Cancel)
		r.Get("/lead-imports/{id}/errors.csv", leadimports.Errors)
		r.Get("/lead-imports/{id}", leadimports.Show)

		r.Get("/leads", leads.Index)
		r.Get("/leads/create", leads.Create)
		r.Post("/leads", leads.Store)
		r.Get("/leads/{id}/edit", leads.Edit)
		r.Put("/leads/{id}", leads.Update)
		r.Post("/leads/{id}/archive", leadarchives.Store)
		r.Get("/leads/{id}", leads.Show)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
