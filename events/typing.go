package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type TypingStatusUpdated struct {
	ConversationID int64  `json:"conversation_id"`
	UserID         int64  `json:"user_id"`
	Name           string `json:"name"`
	IsTyping       bool   `json:"is_typing"`
}

func (TypingStatusUpdated) BroadcastAs() string {
	return "typing.updated"
}

func (e TypingStatusUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("conversations.%d", e.ConversationID))}
}

func (TypingStatusUpdated) BroadcastNow() bool {
	return true
}
