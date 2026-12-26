package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func removeDecksAndDecoupleCards(ctx context.Context) error {
	if err := schema.Alter(ctx, "cards", func(table *schema.Blueprint) {
		table.DropIndex("cards_deck_id_index")
		table.DropConstrainedForeignID("deck_id")
		table.Index("part_of_speech")
	}); err != nil {
		return err
	}

	return schema.DropIfExists(ctx, "decks")
}
