package conversations

import (
	"context"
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

	"app/actions"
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
	ID          int64               `json:"id"`
	Content     string              `json:"content"`
	Sender      ParticipantResponse `json:"sender"`
	DeliveredAt *time.Time          `json:"delivered_at"`
	SeenAt      *time.Time          `json:"seen_at"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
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

	current := models.CurrentUser(r)
	recipientID := conversation.OtherParticipantID(current.ID)

	var message models.Message
	err = db.Transaction(r, func(ctx context.Context) error {
		message = models.Message{
			ConversationID: conversation.ID,
			SenderID:       current.ID,
			Content:        strings.TrimSpace(form.Content),
		}
		if err := model.Create(ctx, &message); err != nil {
			return err
		}

		message, err = model.Query[models.Message]().
			With("sender").
			Find(ctx, message.ID)
		if err != nil {
			return err
		}

		unreadCount, err := actions.UnreadCountForUser(ctx, conversation.ID, recipientID)
		if err != nil {
			return err
		}

		if err := event.Dispatch(broadcast.ToOthers(ctx), events.MessageCreated{
			ID:             message.ID,
			ConversationID: message.ConversationID,
			Content:        message.Content,
			Sender: events.Sender{
				ID:    message.Sender.ID,
				Name:  message.Sender.Name,
				Email: message.Sender.Email,
			},
			DeliveredAt: message.DeliveredAt,
			SeenAt:      message.SeenAt,
			CreatedAt:   message.CreatedAt,
			UpdatedAt:   message.UpdatedAt,
		}); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.UnreadCountUpdated{
			UserID:         recipientID,
			ConversationID: conversation.ID,
			UnreadCount:    unreadCount,
		})
	})
	if err != nil {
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
	conversation, err := actions.ParticipantConversation(r, conversationID, current.ID)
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
		ID:          message.ID,
		Content:     message.Content,
		Sender:      participantResponse(message.Sender),
		DeliveredAt: message.DeliveredAt,
		SeenAt:      message.SeenAt,
		CreatedAt:   message.CreatedAt,
		UpdatedAt:   message.UpdatedAt,
	}
}
