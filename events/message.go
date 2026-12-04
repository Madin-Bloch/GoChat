package events

import (
	"fmt"
	"time"

	"go.laravel.com/broadcast"
)

type MessageCreated struct {
	ID             int64     `json:"id"`
	ConversationID int64     `json:"conversation_id"`
	Content        string    `json:"content"`
	Sender         Sender    `json:"sender"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Sender struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (MessageCreated) BroadcastAs() string {
	return "message.created"
}

func (e MessageCreated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("conversations.%d", e.ConversationID))}
}

func (MessageCreated) BroadcastNow() bool {
	return true
}

type UnreadCountUpdated struct {
	UserID         int64 `json:"user_id"`
	ConversationID int64 `json:"conversation_id"`
	UnreadCount    int64 `json:"unread_count"`
}

func (UnreadCountUpdated) BroadcastAs() string {
	return "unread.updated"
}

func (e UnreadCountUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.UserID))}
}

func (UnreadCountUpdated) BroadcastNow() bool {
	return true
}
