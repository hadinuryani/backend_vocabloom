package registrations

import (
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type RegisterInput struct {
	Name           string `json:"name"`
	Email          string `json:"email" transform:"lowercase"`
	Password       string `json:"password"`
	StudyDirection string `json:"study_direction"`
	DeviceName     string `json:"device_name"`
	Timezone       string `json:"timezone"`
}

func (f *RegisterInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
		rule.Field(&f.StudyDirection, rules.StudyDirection()),
		rule.Field(&f.DeviceName, rule.Max(100)),
		rule.Field(&f.Timezone, rule.Max(64), rules.ValidTimezone()),
	)
}

func Store(r *web.Request) *web.Response {
	var form RegisterInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	direction := form.StudyDirection
	if direction == "" {
		direction = models.DirectionMixed
	}

	tz := form.Timezone
	if tz == "" {
		tz = models.DefaultTimezone
	}

	now := date.Now(r)
	user := models.User{
		Name:             form.Name,
		Email:            form.Email,
		EmailVerifiedAt:  &now,
		Password:         hashed,
		StudyDirection:   direction,
		DailyNewLimit:    10,
		DailyReviewLimit: 50,
		Timezone:         tz,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	token, err := actions.IssueToken(r, &user, form.DeviceName)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"token": token,
		"user":  user,
	})
}
