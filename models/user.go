package models

import (
	"context"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	DirectionEnToId = "en_to_id"
	DirectionIdToEn = "id_to_en"
	DirectionMixed  = "mixed"
	DefaultTimezone = "Asia/Jakarta"
)

type User struct {
	model.Model

	ID               int64      `json:"id"`
	Name             string     `json:"name"`
	Email            string     `json:"email"`
	EmailVerifiedAt  *time.Time `json:"email_verified_at"`
	Password         string     `json:"-"`
	RememberToken    *string    `json:"-"`
	IsAdmin          bool       `json:"is_admin" db:"is_admin,default"`
	StudyDirection   string     `json:"study_direction" db:"study_direction,default"`
	DailyNewLimit    int        `json:"daily_new_limit" db:"daily_new_limit,default"`
	DailyReviewLimit int        `json:"daily_review_limit" db:"daily_review_limit,default"`
	CurrentStreak    int        `json:"current_streak" db:"current_streak,default"`
	LongestStreak    int        `json:"longest_streak" db:"longest_streak,default"`
	QuizPoints       int        `json:"quiz_points" db:"quiz_points,default"`
	LastStudiedAt    *time.Time `json:"last_studied_at" db:"last_studied_at"`
	Timezone         string     `json:"timezone" db:"timezone,default"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Progresses      []UserCardProgress `json:"progresses,omitzero" model:"has_many"`
	ProgressesCount *int               `json:"progresses_count,omitzero" model:"count"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func IsValidTimezone(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	_, err := time.LoadLocation(trimmed)
	return err == nil
}

func (u User) Location(fallback *time.Location) *time.Location {
	if trimmed := strings.TrimSpace(u.Timezone); trimmed != "" {
		if loc, err := time.LoadLocation(trimmed); err == nil {
			return loc
		}
	}
	if loc, err := time.LoadLocation(DefaultTimezone); err == nil {
		return loc
	}
	if fallback != nil {
		return fallback
	}
	return time.UTC
}
