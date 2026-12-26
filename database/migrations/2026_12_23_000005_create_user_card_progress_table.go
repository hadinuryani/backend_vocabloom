package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserCardProgressTable(ctx context.Context) error {
	return schema.Create(ctx, "user_card_progress", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("card_id").Constrained().CascadeOnDelete()
		table.String("stage").Length(20).Default("seed")
		table.Float("ease_factor").Default(2.5)
		table.Float("stability").Default(0)
		table.Integer("interval_days").Default(0)
		table.Integer("repetitions").Default(0)
		table.Integer("lapses").Default(0)
		table.Boolean("is_leech").Default(false)
		table.Timestamp("due_at")
		table.Timestamp("last_reviewed_at").Nullable()
		table.Text("personal_mnemonic").Nullable()
		table.Timestamps()

		table.Unique("user_id", "card_id")
		table.Index("user_id", "due_at")
	})
}
