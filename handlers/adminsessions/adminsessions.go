package adminsessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Admin/Login")
}

func Store(r *web.Request) *web.Response {
	var form LoginForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := auth.AttemptThrottled(r, form.Email, form.Password, form.Remember, rate.PerMinute(5)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin {
		_ = auth.Logout(r)
		return web.Invalid("email", "This account does not have administrator access.")
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
