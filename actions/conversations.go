package actions

import (
	"context"
	"errors"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type unreadCountRow struct {
	ConversationID int64 `db:"conversation_id"`
	UnreadCount    int64 `db:"unread_count"`
}

func UnreadCountsForUser(ctx context.Context, userID int64, conversationIDs []int64) (map[int64]int64, error) {
	counts := make(map[int64]int64, len(conversationIDs))
	if len(conversationIDs) == 0 {
		return counts, nil
	}

	rows, err := db.Table("conversation_unread_counts").
		WhereEq("user_id", userID).
		WhereIn("conversation_id", conversationIDs).
		Get[unreadCountRow](ctx)
	if err != nil {
		return nil, err
	}

	for i := range rows {
		counts[rows[i].ConversationID] = rows[i].UnreadCount
	}

	return counts, nil
}

func UnreadCountForUser(ctx context.Context, conversationID, userID int64) (int64, error) {
	count, err := model.Query[models.ConversationUnreadCount]().
		WhereEq("conversation_id", conversationID).
		WhereEq("user_id", userID).
		Value[int64](ctx, "unread_count")
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return 0, nil
		}
		return 0, err
	}

	return count, nil
}

func MarkConversationAsRead(ctx context.Context, conversationID, userID int64) error {
	affected, err := db.Table("conversation_unread_counts").
		WhereEq("conversation_id", conversationID).
		WhereEq("user_id", userID).
		WhereGt("unread_count", 0).
		Update(ctx, db.Values{
			"unread_count": 0,
			"updated_at":   date.Now(ctx),
		})
	if err != nil {
		return err
	}
	if affected == 0 {
		return nil
	}

	return event.Dispatch(broadcast.ToOthers(ctx), events.UnreadCountUpdated{
		UserID:         userID,
		ConversationID: conversationID,
		UnreadCount:    0,
	})
}
