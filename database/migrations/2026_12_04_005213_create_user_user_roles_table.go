package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserUserRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "user_user_roles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_role_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("user_id", "user_role_id")
	})
}
