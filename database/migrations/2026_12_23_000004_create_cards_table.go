package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCardsTable(ctx context.Context) error {
	return schema.Create(ctx, "cards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deck_id").Constrained().CascadeOnDelete()
		table.String("english_term")
		table.String("indonesian_meaning")
		table.String("phonetic").Length(120).Nullable()
		table.String("part_of_speech").Length(40).Default("noun")
		table.Text("example_en").Nullable()
		table.Text("example_id").Nullable()
		table.Text("cloze_sentence").Nullable()
		table.Text("mnemonic_hint").Nullable()
		table.String("synonyms").Nullable()
		table.String("audio_url").Nullable()
		table.Timestamps()

		table.Index("deck_id")
	})
}
