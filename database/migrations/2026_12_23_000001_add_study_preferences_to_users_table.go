package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStudyPreferencesToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("study_direction").Length(20).Default("mixed")
		table.Integer("daily_new_limit").Default(10)
		table.Integer("daily_review_limit").Default(50)
		table.Integer("current_streak").Default(0)
		table.Integer("longest_streak").Default(0)
		table.Timestamp("last_studied_at").Nullable()
	})
}
