package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addReceiptsToMessagesTable(ctx context.Context) error {
	return schema.Alter(ctx, "messages", func(table *schema.Blueprint) {
		table.Timestamp("delivered_at").Nullable()
		table.Timestamp("seen_at").Nullable()

		table.Index("conversation_id", "sender_id", "delivered_at")
		table.Index("conversation_id", "sender_id", "seen_at")
	})
}
