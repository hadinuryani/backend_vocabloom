package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func IssueToken(ctx context.Context, user *models.User, deviceName string) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}

	if deviceName == "" {
		deviceName = "Vocabloom Client"
	}

	raw := "vb_" + hex.EncodeToString(buf)
	now := date.Now(ctx)
	pat := models.PersonalAccessToken{
		UserID:     user.ID,
		Name:       deviceName,
		TokenHash:  HashToken(raw),
		LastUsedAt: &now,
	}

	if err := model.Create(ctx, &pat); err != nil {
		return "", fmt.Errorf("store access token: %w", err)
	}

	return raw, nil
}

func RevokeToken(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}

	_, err := model.Query[models.PersonalAccessToken]().
		WhereEq("token_hash", HashToken(raw)).
		Delete(ctx)
	if err != nil {
		return fmt.Errorf("revoke access token: %w", err)
	}

	return nil
}
