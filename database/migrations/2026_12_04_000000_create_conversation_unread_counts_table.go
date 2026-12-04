package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConversationUnreadCountsTable(ctx context.Context) error {
	return schema.Create(ctx, "conversation_unread_counts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").References("conversations").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.BigInteger("unread_count").Default(0)
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Unique("conversation_id", "user_id")
		table.Index("user_id", "conversation_id")
	})
}
