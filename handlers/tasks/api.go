package tasks

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

func APIIndex(r *web.Request) *web.Response {
	tasks, err := db.Table("tasks").Latest("created_at").Get[models.Task](r.Context())
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(map[string]any{"data": tasks})
}

func APIStore(r *web.Request) *web.Response {
	type input struct {
		Title string `json:"title"`
	}

	form, err := r.Bind[input]()
	if err != nil {
		res := web.JSON(map[string]string{"error": "invalid input"})
		res.Status = http.StatusUnprocessableEntity
		return res
	}

	title := strings.TrimSpace(form.Title)
	if title == "" {
		res := web.JSON(map[string]string{"error": "title is required"})
		res.Status = http.StatusUnprocessableEntity
		return res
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

	res := web.JSON(map[string]any{"data": task})
	res.Status = http.StatusCreated
	return res
}

func APIToggle(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	task, err := db.Table("tasks").Find[models.Task](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	updated, err := db.Table("tasks").WhereEq("id", id).UpdateReturning[models.Task](r.Context(), db.Values{
		"completed":  !task.Completed,
		"updated_at": time.Now(),
	})
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(map[string]any{"data": updated})
}

func APIDestroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	_, err = db.Table("tasks").WhereEq("id", id).Delete(r.Context())
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.NoContent()
}
