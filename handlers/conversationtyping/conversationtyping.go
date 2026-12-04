package conversationtyping

import (
	"errors"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type TypingState struct {
	IsTyping *bool `json:"is_typing"`
}

func (f *TypingState) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IsTyping, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	conversationID, err := r.PathInt("conversation")
	if err != nil {
		return web.Abort(404)
	}

	current := models.CurrentUser(r)
	conversation, err := actions.ParticipantConversation(r, conversationID, current.ID)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}

	form, err := r.Validate[TypingState]()
	if err != nil {
		return web.Fail(err)
	}

	isTyping := *form.IsTyping
	if err := event.Dispatch(broadcast.ToOthers(r), events.TypingStatusUpdated{
		ConversationID: conversation.ID,
		UserID:         current.ID,
		Name:           current.Name,
		IsTyping:       isTyping,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"conversation_id": conversation.ID,
		"is_typing":       isTyping,
	})
}
