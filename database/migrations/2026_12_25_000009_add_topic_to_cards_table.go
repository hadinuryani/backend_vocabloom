package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTopicToCardsTable(ctx context.Context) error {
	return schema.Alter(ctx, "cards", func(table *schema.Blueprint) {
		table.String("topic").Length(64).Nullable()
		table.Index("topic")
	})
}
