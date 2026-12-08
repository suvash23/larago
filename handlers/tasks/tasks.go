package tasks

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	tasks, err := db.Table("tasks").Latest("created_at").Get[models.Task](r.Context())
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return inertia.Render("Tasks/Index", inertia.Props{
		"tasks": tasks,
	})
}

func Store(r *web.Request) *web.Response {
	type input struct {
		Title string `json:"title"`
	}

	form, err := r.Bind[input]()
	if err != nil {
		return web.Redirect("/")
	}

	title := strings.TrimSpace(form.Title)
	if title == "" {
		return web.Redirect("/")
	}

	now := time.Now()
	task, err := db.Table("tasks").InsertReturning[models.Task](r.Context(), db.Values{
		"title":      title,
		"completed":  false,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	_, _ = queue.Dispatch(r.Context(), jobs.LogTaskActivity{
		TaskID: task.ID,
		Title:  task.Title,
		Action: "created",
	})

	return web.Redirect("/")
}

func Toggle(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	task, err := db.Table("tasks").Find[models.Task](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	_, err = db.Table("tasks").WhereEq("id", id).Update(r.Context(), db.Values{
		"completed":  !task.Completed,
		"updated_at": time.Now(),
	})
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	action := "reopened"
	if !task.Completed {
		action = "completed"
	}
	_, _ = queue.Dispatch(r.Context(), jobs.LogTaskActivity{
		TaskID: task.ID,
		Title:  task.Title,
		Action: action,
	})

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	_, err = db.Table("tasks").WhereEq("id", id).Delete(r.Context())
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.Redirect("/")
}
