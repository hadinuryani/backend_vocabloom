package adminusers

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type UserFilters struct {
	Search string `json:"search"`
}

type UpdateAdminUser struct {
	IsAdmin        validation.Sometimes[bool]   `json:"is_admin"`
	StudyDirection validation.Sometimes[string] `json:"study_direction"`
	DailyNewLimit  validation.Sometimes[int]    `json:"daily_new_limit"`
}

func (f *UpdateAdminUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StudyDirection, rule.Required, rules.StudyDirection()),
		rule.Field(&f.DailyNewLimit, rule.Required, rule.Min(1), rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	var filters UserFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().
		WithCount("progresses").
		When(filters.Search != "", func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereGroup(func(g *model.Builder[models.User]) *model.Builder[models.User] {
				return g.WhereContains("name", filters.Search).
					OrWhereGroup(func(og *model.Builder[models.User]) *model.Builder[models.User] {
						return og.WhereContains("email", filters.Search)
					})
			})
		}).
		OrderBy("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users/Index", inertia.Props{
		"users":   users.WithQueryString(),
		"filters": filters,
	})
}

func Update(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	var form UpdateAdminUser
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if form.IsAdmin.Present && !form.IsAdmin.Value && current != nil && target.ID == current.ID {
		return web.Invalid("is_admin", "Cannot revoke your own administrator access.")
	}

	if err := model.Update(r, &target, db.Values{
		"is_admin":        form.IsAdmin,
		"study_direction": form.StudyDirection,
		"daily_new_limit": form.DailyNewLimit,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Data pengguna berhasil diperbarui.")

	return web.Back()
}
