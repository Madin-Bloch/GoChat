package conversations

import (
	"errors"
	"strings"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type NewMessage struct {
	Content string `json:"content"`
}

func (f *NewMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required, rule.Max(10000)),
	)
}

type MessageResponse struct {
	ID        int64               `json:"id"`
	Content   string              `json:"content"`
	Sender    ParticipantResponse `json:"sender"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}

func MessageStore(r *web.Request) *web.Response {
	conversation, failure := participantConversation(r)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[NewMessage]()
	if err != nil {
		return web.Fail(err)
	}

	message := models.Message{
		ConversationID: conversation.ID,
		SenderID:       models.CurrentUser(r).ID,
		Content:        strings.TrimSpace(form.Content),
	}
	if err := model.Create(r, &message); err != nil {
		return web.Fail(err)
	}

	message, err = model.Query[models.Message]().
		With("sender").
		Find(r, message.ID)
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(broadcast.ToOthers(r), events.MessageCreated{
		ID:             message.ID,
		ConversationID: message.ConversationID,
		Content:        message.Content,
		Sender: events.Sender{
			ID:    message.Sender.ID,
			Name:  message.Sender.Name,
			Email: message.Sender.Email,
		},
		CreatedAt: message.CreatedAt,
		UpdatedAt: message.UpdatedAt,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Created(messageResponse(&message))
}

func MessageIndex(r *web.Request) *web.Response {
	conversation, failure := participantConversation(r)
	if failure != nil {
		return failure
	}

	messages, err := model.Query[models.Message]().
		WhereEq("conversation_id", conversation.ID).
		With("sender").
		OrderBy("created_at").
		OrderBy("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(messages.Map(func(message models.Message) MessageResponse {
		return messageResponse(&message)
	}))
}

func participantConversation(r *web.Request) (models.Conversation, *web.Response) {
	conversationID, err := r.PathInt("conversation")
	if err != nil {
		return models.Conversation{}, web.Abort(404)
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
			return models.Conversation{}, web.Abort(404)
		}
		return models.Conversation{}, web.Fail(err)
	}

	return conversation, nil
}

func messageResponse(message *models.Message) MessageResponse {
	return MessageResponse{
		ID:        message.ID,
		Content:   message.Content,
		Sender:    participantResponse(message.Sender),
		CreatedAt: message.CreatedAt,
		UpdatedAt: message.UpdatedAt,
	}
}
