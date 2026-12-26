package studyreviews

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type SubmitReviewInput struct {
	CardID     int64  `json:"card_id"`
	Rating     int    `json:"rating"`
	Direction  string `json:"direction"`
	ReviewMode string `json:"review_mode"`
	DurationMs int    `json:"duration_ms"`
}

func (f *SubmitReviewInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CardID, rule.Required),
		rule.Field(&f.Rating, rule.Required, rule.Min(models.RatingAgain), rule.Max(models.RatingEasy)),
		rule.Field(&f.Direction, rules.ReviewDirection()),
		rule.Field(&f.ReviewMode, rules.ReviewMode()),
		rule.Field(&f.DurationMs, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	var form SubmitReviewInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	card, err := model.Find[models.Card](r, form.CardID)
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.RecordReview(r, models.CurrentUser(r), actions.ReviewSubmission{
		CardID:       card.ID,
		Rating:       form.Rating,
		Direction:    form.Direction,
		ReviewMode:   form.ReviewMode,
		DurationMs:   form.DurationMs,
		PartOfSpeech: card.PartOfSpeech,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result)
}
