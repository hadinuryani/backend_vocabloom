package profiles

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type UpdateProfileInput struct {
	Name             validation.Sometimes[string] `json:"name"`
	StudyDirection   validation.Sometimes[string] `json:"study_direction"`
	DailyNewLimit    validation.Sometimes[int]    `json:"daily_new_limit"`
	DailyReviewLimit validation.Sometimes[int]    `json:"daily_review_limit"`
	Timezone         validation.Sometimes[string] `json:"timezone"`
}

func (f *UpdateProfileInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.StudyDirection, rule.Required, rules.StudyDirection()),
		rule.Field(&f.DailyNewLimit, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.DailyReviewLimit, rule.Required, rule.Min(5), rule.Max(500)),
		rule.Field(&f.Timezone, rule.Required, rule.Max(64), rules.ValidTimezone()),
	)
}

func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"user": models.CurrentUser(r),
	})
}

func Update(r *web.Request) *web.Response {
	var form UpdateProfileInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{
		"name":               form.Name,
		"study_direction":    form.StudyDirection,
		"daily_new_limit":    form.DailyNewLimit,
		"daily_review_limit": form.DailyReviewLimit,
		"timezone":           form.Timezone,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"user": user,
	})
}
