package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type loginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *loginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type registerForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *registerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Min(6)),
	)
}

func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[loginForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, strings.TrimSpace(form.Email), form.Password, true); err != nil {
		return inertia.Render("Auth/Login", inertia.Props{
			"errors": map[string]string{
				"email": "Invalid email or password.",
			},
		})
	}

	r.Session().Forget(models.ActiveWorkspaceKey)

	return web.Redirect("/app")
}

func ShowRegister(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[registerForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r.Context(), form.Password)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	var user models.User
	var initialWorkspaceID int64
	err = db.Transaction(r, func(tx context.Context) error {
		now := date.Now(tx)
		created, err := db.Table("users").InsertReturning[models.User](tx, db.Values{
			"name":       strings.TrimSpace(form.Name),
			"email":      strings.TrimSpace(strings.ToLower(form.Email)),
			"password":   hashed,
			"created_at": now,
			"updated_at": now,
		})
		if err != nil {
			return err
		}
		user = created

		workspace, err := actions.CreateWorkspace(tx, user.ID, models.DefaultWorkspaceName)
		if err == nil {
			initialWorkspaceID = workspace.ID
		}
		return err
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "registration and initial workspace creation failed", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	r.Session().Put(models.ActiveWorkspaceKey, initialWorkspaceID)

	return web.Redirect("/app")
}

func Logout(r *web.Request) *web.Response {
	_ = auth.Logout(r)
	return web.Redirect("/login")
}
