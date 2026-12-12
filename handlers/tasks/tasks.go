package tasks

import (
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/events"
	"app/jobs"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	tasks, err := db.Table("tasks").
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Get[models.Task](r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	return inertia.Render("Tasks/Index", inertia.Props{
		"tasks": tasks,
		"user":  user,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTask]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	now := time.Now()
	values := form.values(now)
	values["user_id"] = user.ID
	values["completed"] = false
	values["created_at"] = now

	task, err := db.Table("tasks").InsertReturning[models.Task](r.Context(), values)
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	_, _ = queue.Dispatch(r.Context(), jobs.LogTaskActivity{
		TaskID: task.ID,
		Title:  task.Title,
		Action: "created",
	})
	_ = event.Dispatch(r.Context(), events.TaskUpdated{
		UserID: user.ID,
		TaskID: task.ID,
		Action: "created",
	})

	return web.Redirect("/")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	form, err := r.Validate[StoreTask]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	_, err = db.Table("tasks").
		WhereEq("id", id).
		WhereEq("user_id", user.ID).
		Update(r.Context(), form.values(time.Now()))
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	_ = event.Dispatch(r.Context(), events.TaskUpdated{
		UserID: user.ID,
		TaskID: id,
		Action: "updated",
	})

	return web.Redirect("/")
}

func Toggle(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	user := models.CurrentUser(r.Context())
	task, err := db.Table("tasks").WhereEq("user_id", user.ID).Find[models.Task](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	_, err = db.Table("tasks").WhereEq("id", id).Update(r.Context(), db.Values{
		"completed":  !task.Completed,
		"updated_at": time.Now(),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index query failed", "error", err)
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
	_ = event.Dispatch(r.Context(), events.TaskUpdated{
		UserID: user.ID,
		TaskID: task.ID,
		Action: action,
	})

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	user := models.CurrentUser(r.Context())
	_, err = db.Table("tasks").WhereEq("id", id).WhereEq("user_id", user.ID).Delete(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	_ = event.Dispatch(r.Context(), events.TaskUpdated{
		UserID: user.ID,
		TaskID: id,
		Action: "deleted",
	})

	return web.Redirect("/")
}
