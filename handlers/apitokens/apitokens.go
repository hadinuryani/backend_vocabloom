package apitokens

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type LoginInput struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *LoginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.DeviceName, rule.Max(100)),
	)
}

func User(r *web.Request) (*models.User, error) {
	raw := r.BearerToken()
	if raw == "" {
		return nil, nil
	}

	pat, err := model.Query[models.PersonalAccessToken]().
		WhereEq("token_hash", actions.HashToken(raw)).
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	now := date.Now(r)
	if pat.ExpiresAt != nil && now.After(*pat.ExpiresAt) {
		return nil, nil
	}

	user, err := model.Find[models.User](r, pat.UserID)
	return auth.Found(&user, err)
}

func Store(r *web.Request) *web.Response {
	var form LoginInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().
		WhereEq("email", form.Email).
		First(r)
	if db.IsNotFound(err) || (err == nil && !hash.Check(form.Password, user.Password)) {
		return web.JSON(map[string]any{
			"message": "Email atau kata sandi tidak sesuai.",
			"errors": map[string][]string{
				"email": {"Email atau kata sandi tidak sesuai."},
			},
		}).WithStatus(http.StatusUnprocessableEntity)
	}
	if err != nil {
		return web.Fail(err)
	}

	token, err := actions.IssueToken(r, &user, form.DeviceName)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"token": token,
		"user":  user,
	})
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.RevokeToken(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
