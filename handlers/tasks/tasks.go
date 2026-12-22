package tasks

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type taskFilters struct {
	Search string `json:"q"`
	Sort   string `json:"sort"`
	Page   int    `json:"page"`
}

func (f *taskFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.Sort, rule.In("created", "priority", "due_date")),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	filters := taskFilters{
		Sort: "created",
		Page: 1,
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	search := strings.TrimSpace(filters.Search)
	page := filters.Page
	const perPage = 10

	base := db.Table("tasks").WhereEq("user_id", user.ID)
	if search != "" {
		base = base.WhereLike("title", "%"+search+"%", false)
	}

	total, err := base.Count(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index count failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	ordered := base.Reorder()
	switch filters.Sort {
	case "priority":
		ordered = ordered.InOrderOf("priority", "high", "medium", "low").OrderBy("id")
	case "due_date":
		ordered = ordered.OrderBy("due_date").OrderBy("id")
	default:
		ordered = ordered.Latest("created_at").OrderBy("id")
	}

	tasks, err := ordered.ForPage(page, perPage).Get[models.Task](r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	activities, err := db.Table("task_activities").
		WhereEq("user_id", user.ID).
		Latest("created_at").
		OrderByDesc("id").
		Limit(10).
		Get[models.TaskActivity](r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index activity query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	return inertia.Render("Tasks/Index", inertia.Props{
		"tasks":      tasks,
		"activities": activities,
		"user":       user,
		"search":     search,
		"sort":       filters.Sort,
		"page":       page,
		"lastPage":   lastPage,
		"total":      total,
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

	if err := dispatchTaskActivity(r.Context(), user.ID, task.ID, task.Title, "created"); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/app")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	task, err := db.Table("tasks").Find[models.Task](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreTask]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	_, err = db.Table("tasks").
		WhereEq("id", id).
		Update(r.Context(), form.values(time.Now()))
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	task.Title = strings.TrimSpace(form.Title)
	if err := dispatchTaskActivity(r.Context(), user.ID, id, task.Title, "updated"); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/app")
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
	if err := auth.Authorize(r, models.ToggleTask(&task)); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())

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
	if err := dispatchTaskActivity(r.Context(), user.ID, task.ID, task.Title, action); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/app")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	task, err := db.Table("tasks").Find[models.Task](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.DeleteTask(&task)); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())

	_, err = db.Table("tasks").WhereEq("id", id).Delete(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "tasks.Index query failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	if err := dispatchTaskActivity(r.Context(), user.ID, task.ID, task.Title, "deleted"); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/app")
}

func dispatchTaskActivity(ctx context.Context, userID, taskID int64, title, action string) error {
	return event.Dispatch(ctx, events.TaskUpdated{
		UserID:    userID,
		TaskID:    taskID,
		TaskTitle: title,
		Action:    action,
	})
}
