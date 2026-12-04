package conversations

import (
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewConversation struct {
	UserID int64 `json:"user_id"`
}

func (f *NewConversation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]()),
	)
}

type ParticipantResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ConversationResponse struct {
	ID             int64               `json:"id"`
	ParticipantOne ParticipantResponse `json:"participant_one"`
	ParticipantTwo ParticipantResponse `json:"participant_two"`
	UnreadCount    int64               `json:"unread_count"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

func Index(r *web.Request) *web.Response {
	current := models.CurrentUser(r)

	conversations, err := model.Query[models.Conversation]().
		WhereGroup(func(q *model.Builder[models.Conversation]) *model.Builder[models.Conversation] {
			return q.WhereEq("participant_one_id", current.ID).OrWhereEq("participant_two_id", current.ID)
		}).
		With("participant_one", "participant_two").
		Latest("updated_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	conversationIDs := make([]int64, len(conversations))
	for i := range conversations {
		conversationIDs[i] = conversations[i].ID
	}

	counts, err := actions.UnreadCountsForUser(r, current.ID, conversationIDs)
	if err != nil {
		return web.Fail(err)
	}

	response := make([]ConversationResponse, 0, len(conversations))
	for i := range conversations {
		item := conversationResponse(&conversations[i])
		item.UnreadCount = counts[conversations[i].ID]
		response = append(response, item)
	}

	return web.JSON(response)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewConversation]()
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if form.UserID == current.ID {
		return web.Invalid("user_id", "You cannot start a conversation with yourself.")
	}

	participantOneID, participantTwoID := orderedParticipants(current.ID, form.UserID)

	conversation, err := model.Query[models.Conversation]().
		WhereEq("participant_one_id", participantOneID).
		WhereEq("participant_two_id", participantTwoID).
		With("participant_one", "participant_two").
		First(r)
	if err == nil {
		return existingConversationResponse(r, &conversation, current.ID)
	}
	var notFound *db.NotFoundError
	if !errors.As(err, &notFound) {
		return web.Fail(err)
	}

	conversation = models.Conversation{
		ParticipantOneID: participantOneID,
		ParticipantTwoID: participantTwoID,
	}
	if err := model.Create(r, &conversation); err != nil {
		if db.IsUniqueViolation(err) {
			conversation, err = model.Query[models.Conversation]().
				WhereEq("participant_one_id", participantOneID).
				WhereEq("participant_two_id", participantTwoID).
				With("participant_one", "participant_two").
				First(r)
			if err != nil {
				return web.Fail(err)
			}
			return existingConversationResponse(r, &conversation, current.ID)
		}
		return web.Fail(err)
	}

	conversation, err = model.Query[models.Conversation]().
		With("participant_one", "participant_two").
		Find(r, conversation.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(conversationResponse(&conversation))
}

func Show(r *web.Request) *web.Response {
	current := models.CurrentUser(r)
	conversationID, err := r.PathInt("conversation")
	if err != nil {
		return web.Fail(err)
	}

	conversation, err := model.Query[models.Conversation]().
		WhereEq("id", conversationID).
		WhereGroup(func(q *model.Builder[models.Conversation]) *model.Builder[models.Conversation] {
			return q.WhereEq("participant_one_id", current.ID).OrWhereEq("participant_two_id", current.ID)
		}).
		With("participant_one", "participant_two").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.MarkConversationAsRead(r, conversation.ID, current.ID); err != nil {
		return web.Fail(err)
	}

	response := conversationResponse(&conversation)
	response.UnreadCount = 0
	return web.JSON(response)
}

func existingConversationResponse(r *web.Request, conversation *models.Conversation, userID int64) *web.Response {
	unreadCount, err := actions.UnreadCountForUser(r, conversation.ID, userID)
	if err != nil {
		return web.Fail(err)
	}

	response := conversationResponse(conversation)
	response.UnreadCount = unreadCount
	return web.JSON(response)
}

func orderedParticipants(first, second int64) (int64, int64) {
	if first <= second {
		return first, second
	}
	return second, first
}

func conversationResponse(conversation *models.Conversation) ConversationResponse {
	return ConversationResponse{
		ID:             conversation.ID,
		ParticipantOne: participantResponse(conversation.ParticipantOne),
		ParticipantTwo: participantResponse(conversation.ParticipantTwo),
		CreatedAt:      conversation.CreatedAt,
		UpdatedAt:      conversation.UpdatedAt,
	}
}

func participantResponse(user *models.User) ParticipantResponse {
	if user == nil {
		return ParticipantResponse{}
	}
	return ParticipantResponse{ID: user.ID, Name: user.Name, Email: user.Email}
}
