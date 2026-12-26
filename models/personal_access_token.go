package models

import (
	"time"

	"go.laravel.com/model"
)

type PersonalAccessToken struct {
	model.Model

	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id" db:"user_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-" db:"token_hash"`
	LastUsedAt *time.Time `json:"last_used_at" db:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
