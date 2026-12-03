package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createConversationsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "conversations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("participant_one_id").References("users").CascadeOnDelete()
		table.ForeignID("participant_two_id").References("users").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("conversations_participant_order_check", "participant_one_id < participant_two_id")
		table.Unique("participant_one_id", "participant_two_id")
		table.Index("participant_one_id")
		table.Index("participant_two_id")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		create or replace function normalize_conversation_participants()
		returns trigger
		language plpgsql
		as $$
		declare
			temporary_id bigint;
		begin
			if new.participant_one_id > new.participant_two_id then
				temporary_id := new.participant_one_id;
				new.participant_one_id := new.participant_two_id;
				new.participant_two_id := temporary_id;
			end if;
			return new;
		end;
		$$
	`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		create trigger conversations_normalize_participants
		before insert or update of participant_one_id, participant_two_id
		on conversations
		for each row
		execute function normalize_conversation_participants()
	`)

	return err
}
