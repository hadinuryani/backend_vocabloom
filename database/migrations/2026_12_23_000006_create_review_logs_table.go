package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReviewLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "review_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("card_id").Constrained().CascadeOnDelete()
		table.Integer("rating")
		table.String("direction").Length(20).Default("en_to_id")
		table.String("review_mode").Length(20).Default("flip")
		table.String("previous_stage").Length(20)
		table.String("new_stage").Length(20)
		table.Integer("scheduled_days").Default(0)
		table.Integer("duration_ms").Default(0)
		table.Timestamp("reviewed_at")
		table.Timestamps()

		table.Index("user_id", "reviewed_at")
	})
}
