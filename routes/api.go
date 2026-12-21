package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/tasks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/login", apitokens.LoginStore).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-login"))

	route.Middleware(
		auth.Via(apitokens.User),
		middleware.ThrottlePerMinute(60).WithBucket("api-tasks"),
	).Group(func(r *routing.Router) {
		r.Get("/tasks", tasks.APIIndex)
		r.Post("/tasks", tasks.APIStore)
		r.Patch("/tasks/{id}", tasks.APIUpdate)
		r.Patch("/tasks/{id}/toggle", tasks.APIToggle)
		r.Delete("/tasks/{id}", tasks.APIDestroy)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
