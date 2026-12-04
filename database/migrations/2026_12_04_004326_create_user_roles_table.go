package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.JSON("permissions")
		table.Boolean("is_system_admin")
		table.Timestamps()
	})
}
