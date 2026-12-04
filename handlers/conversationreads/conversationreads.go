package conversationreads

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	conversationID, err := r.PathInt("conversation")
	if err != nil {
		return web.Abort(404)
	}

	current := models.CurrentUser(r)
	conversation, err := model.Query[models.Conversation]().
		WhereEq("id", conversationID).
		WhereGroup(func(q *model.Builder[models.Conversation]) *model.Builder[models.Conversation] {
			return q.WhereEq("participant_one_id", current.ID).OrWhereEq("participant_two_id", current.ID)
		}).
		First(r)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}

	if err := actions.MarkConversationAsRead(r, conversation.ID, current.ID); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"conversation_id": conversation.ID,
		"unread_count":    0,
	})
}
