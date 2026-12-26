package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDecksTable(ctx context.Context) error {
	return schema.Create(ctx, "decks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("title")
		table.Text("description").Nullable()
		table.String("category").Length(80).Default("General")
		table.String("level_tag").Length(20).Default("A2")
		table.String("source_lang").Length(10).Default("en")
		table.String("target_lang").Length(10).Default("id")
		table.String("accent_color").Length(20).Default("#2563EB")
		table.Boolean("is_public").Default(false)
		table.Timestamps()

		table.Index("user_id", "is_public")
	})
}
