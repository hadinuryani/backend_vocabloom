package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addQuizPointsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Integer("quiz_points").Default(0)
	})
}
