package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	StageSeed   = "seed"
	StageSprout = "sprout"
	StageBud    = "bud"
	StageBloom  = "bloom"
	StageWilted = "wilted"
)

type UserCardProgress struct {
	model.Model

	ID               int64      `json:"id"`
	UserID           int64      `json:"user_id" db:"user_id"`
	CardID           int64      `json:"card_id" db:"card_id"`
	Stage            string     `json:"stage" db:"stage,default"`
	EaseFactor       float64    `json:"ease_factor" db:"ease_factor,default"`
	Stability        float64    `json:"stability" db:"stability,default"`
	IntervalDays     int        `json:"interval_days" db:"interval_days,default"`
	Repetitions      int        `json:"repetitions" db:"repetitions,default"`
	Lapses           int        `json:"lapses" db:"lapses,default"`
	IsLeech          bool       `json:"is_leech" db:"is_leech,default"`
	DueAt            time.Time  `json:"due_at" db:"due_at"`
	LastReviewedAt   *time.Time `json:"last_reviewed_at" db:"last_reviewed_at"`
	PersonalMnemonic *string    `json:"personal_mnemonic" db:"personal_mnemonic"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Card *Card `json:"card,omitzero" model:"belongs_to"`
}

func (UserCardProgress) TableName() string {
	return "user_card_progress"
}

func (p UserCardProgress) EffectiveStage(now time.Time) string {
	if p.Stage != StageSeed && now.After(p.DueAt.Add(24*time.Hour)) {
		return StageWilted
	}
	if p.Stage == "" {
		return StageSeed
	}
	return p.Stage
}
