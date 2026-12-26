package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	RatingAgain = 1
	RatingHard  = 2
	RatingGood  = 3
	RatingEasy  = 4

	ModeFlip   = "flip"
	ModeCloze  = "cloze"
	ModeTyping = "typing"
	ModeQuiz   = "quiz"
)

type ReviewLog struct {
	model.Model

	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id" db:"user_id"`
	CardID        int64     `json:"card_id" db:"card_id"`
	Rating        int       `json:"rating"`
	Direction     string    `json:"direction" db:"direction,default"`
	ReviewMode    string    `json:"review_mode" db:"review_mode,default"`
	PreviousStage string    `json:"previous_stage" db:"previous_stage"`
	NewStage      string    `json:"new_stage" db:"new_stage"`
	ScheduledDays int       `json:"scheduled_days" db:"scheduled_days,default"`
	DurationMs    int       `json:"duration_ms" db:"duration_ms,default"`
	ReviewedAt    time.Time `json:"reviewed_at" db:"reviewed_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
