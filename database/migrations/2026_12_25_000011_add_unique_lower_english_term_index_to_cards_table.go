package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addUniqueLowerEnglishTermIndexToCardsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS cards_english_term_lower_unique ON cards (LOWER(english_term))")
	return err
}
