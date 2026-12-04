package conversationdeliveries

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	conversationID, err := r.PathInt("conversation")
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	conversation, err := actions.ParticipantConversation(r, conversationID, current.ID)
	if err != nil {
		return web.Fail(err)
	}

	deliveredIDs, err := actions.MarkConversationAsDelivered(r, conversation.ID, current.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"conversation_id": conversation.ID,
		"delivered_ids":   deliveredIDs,
	})
}
