package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPresenceToUsersAndUserPresencesTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("last_seen_at").Nullable()
		table.Index("last_seen_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "user_presences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("client_id")
		table.Timestamp("last_active_at")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Unique("user_id", "client_id")
		table.Index("last_active_at")
	})
}
