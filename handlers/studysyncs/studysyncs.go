package studysyncs

import (
	"strings"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type SyncReviewItem struct {
	EnglishTerm string `json:"english_term"`
	Rating      int    `json:"rating"`
	Direction   string `json:"direction"`
	ReviewMode  string `json:"review_mode"`
	DurationMs  int    `json:"duration_ms"`
	ReviewedAt  string `json:"reviewed_at"`
}

func (i *SyncReviewItem) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.EnglishTerm, rule.Required, rule.Max(200)),
		rule.Field(&i.Rating, rule.Required, rule.Min(models.RatingAgain), rule.Max(models.RatingEasy)),
		rule.Field(&i.Direction, rules.ReviewDirection()),
		rule.Field(&i.ReviewMode, rules.ReviewMode()),
		rule.Field(&i.DurationMs, rule.Min(0)),
		rule.Field(&i.ReviewedAt, rules.RFC3339Timestamp()),
	)
}

type StoreGuestSync struct {
	Mode    string           `json:"mode" transform:"lowercase"`
	Reviews []SyncReviewItem `json:"reviews"`
}

func (f *StoreGuestSync) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Mode, rule.In(actions.SyncModeMergeNew, actions.SyncModeApply)),
		rule.Field(&f.Reviews, rule.Required, rule.Min(1), rule.Max(200)),
	)
}

func Store(r *web.Request) *web.Response {
	var form StoreGuestSync
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	items := make([]actions.GuestSyncItem, 0, len(form.Reviews))
	for _, row := range form.Reviews {
		var reviewedAt *time.Time
		if raw := strings.TrimSpace(row.ReviewedAt); raw != "" {
			if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
				utc := parsed.UTC()
				reviewedAt = &utc
			}
		}
		items = append(items, actions.GuestSyncItem{
			EnglishTerm: row.EnglishTerm,
			Rating:      row.Rating,
			Direction:   row.Direction,
			ReviewMode:  row.ReviewMode,
			DurationMs:  row.DurationMs,
			ReviewedAt:  reviewedAt,
		})
	}

	result, err := actions.SyncBatchReviews(r, models.CurrentUser(r), items, form.Mode)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result)
}
