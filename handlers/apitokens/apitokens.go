package apitokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	sum := sha256.Sum256([]byte(token))
	hashValue := hex.EncodeToString(sum[:])
	user, err := db.Table("users").
		WhereEq("api_token_hash", hashValue).
		First[models.User](r.Context())
	if err != nil {
		return nil, nil
	}

	return &user, nil
}

func LoginStore(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := db.Table("users").
		WhereEq("email", strings.ToLower(strings.TrimSpace(form.Email))).
		First[models.User](r.Context())
	if err != nil || !hash.Check(form.Password, user.Password) {
		return web.Abort(http.StatusUnauthorized)
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	token := hex.EncodeToString(tokenBytes)

	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])
	if _, err := db.Table("users").
		WhereEq("id", user.ID).
		Update(r.Context(), db.Values{"api_token_hash": tokenHash}); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(map[string]string{"token": token})
}
