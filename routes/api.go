package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/tasks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/tasks", tasks.APIIndex)
	route.Post("/tasks", tasks.APIStore)
	route.Patch("/tasks/{id}/toggle", tasks.APIToggle)
	route.Delete("/tasks/{id}", tasks.APIDestroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
