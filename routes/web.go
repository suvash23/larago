package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authHandler "app/handlers/auth"
	"app/handlers/tasks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", authHandler.ShowLogin).Name("login")
	route.Post("/login", authHandler.Login)
	route.Get("/register", authHandler.ShowRegister)
	route.Post("/register", authHandler.Register)
	route.Post("/logout", authHandler.Logout)

	route.Middleware(auth.Authenticate{}).Group(func(r *routing.Router) {
		r.Get("/", tasks.Index)
		r.Post("/tasks", tasks.Store)
		r.Patch("/tasks/{id}", tasks.Update)
		r.Patch("/tasks/{id}/toggle", tasks.Toggle)
		r.Delete("/tasks/{id}", tasks.Destroy)

		r.Get("/api/tasks", tasks.APIIndex)
		r.Post("/api/tasks", tasks.APIStore)
		r.Patch("/api/tasks/{id}", tasks.APIUpdate)
		r.Patch("/api/tasks/{id}/toggle", tasks.APIToggle)
		r.Delete("/api/tasks/{id}", tasks.APIDestroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
