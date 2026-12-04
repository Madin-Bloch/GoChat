package routes

import (
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("conversations.{conversation}", authorizeConversation)
	channel.Private("users.{user}", authorizeUser)
	channel.Presence("online", authorizeOnline)
}

func authorizeConversation(r *web.Request) (bool, error) {
	user := r.User[models.User]()
	if user == nil {
		return false, nil
	}

	conversation, err := model.FromRoute[models.Conversation](r, "conversation")
	if err != nil {
		return false, err
	}

	return conversation.ParticipantOneID == user.ID || conversation.ParticipantTwoID == user.ID, nil
}

func authorizeUser(r *web.Request) (bool, error) {
	user := r.User[models.User]()
	if user == nil {
		return false, nil
	}

	userID, err := r.PathInt("user")
	if err != nil {
		return false, err
	}

	return userID == user.ID, nil
}

func authorizeOnline(r *web.Request) (*broadcast.Member, error) {
	user := r.User[models.User]()
	if user == nil {
		return nil, nil
	}

	return &broadcast.Member{
		ID: strconv.FormatInt(user.ID, 10),
		Info: map[string]any{
			"id": user.ID,
		},
	}, nil
}
