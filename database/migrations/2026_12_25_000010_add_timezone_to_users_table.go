package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTimezoneToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("timezone").Length(64).Default("Asia/Jakarta")
	})
}
