package auth

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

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

	now := time.Now()
	user, err := db.Table("users").InsertReturning[models.User](r.Context(), db.Values{
		"name":       strings.TrimSpace(form.Name),
		"email":      strings.TrimSpace(strings.ToLower(form.Email)),
		"password":   hashed,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.Redirect("/app")
}

func Logout(r *web.Request) *web.Response {
	_ = auth.Logout(r)
	return web.Redirect("/login")
}
