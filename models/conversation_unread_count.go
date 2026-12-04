package models

import "time"

type ConversationUnreadCount struct {
	ID             int64     `json:"id"`
	ConversationID int64     `json:"conversation_id"`
	UserID         int64     `json:"user_id"`
	UnreadCount    int64     `json:"unread_count" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Conversation *Conversation `json:"conversation,omitzero" model:"belongs_to"`
	User         *User         `json:"user,omitzero" model:"belongs_to"`
}
