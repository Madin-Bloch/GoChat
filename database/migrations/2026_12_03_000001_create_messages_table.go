package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").References("conversations").CascadeOnDelete()
		table.ForeignID("sender_id").References("users").CascadeOnDelete()
		table.Text("content")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("conversation_id", "created_at", "id")
		table.Index("sender_id")
	})
}
