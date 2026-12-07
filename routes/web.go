package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/tasks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", tasks.Index)
	route.Post("/tasks", tasks.Store)
	route.Patch("/tasks/{id}/toggle", tasks.Toggle)
	route.Delete("/tasks/{id}", tasks.Destroy)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
