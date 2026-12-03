package models

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Message struct {
	ID             int64     `json:"id"`
	ConversationID int64     `json:"conversation_id"`
	SenderID       int64     `json:"sender_id"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Conversation *Conversation `json:"conversation,omitzero" model:"belongs_to"`
	Sender       *User         `json:"sender,omitzero" model:"belongs_to,foreign_key=sender_id"`
}

func (m *Message) Creating(ctx context.Context) error {
	return m.validate(ctx)
}

func (m *Message) Updating(ctx context.Context, values db.Values) error {
	if content, ok := values["content"].(string); ok {
		m.Content = content
	}
	if conversationID, ok := values["conversation_id"].(int64); ok {
		m.ConversationID = conversationID
	}
	if senderID, ok := values["sender_id"].(int64); ok {
		m.SenderID = senderID
	}

	return m.validate(ctx)
}

func (m *Message) validate(ctx context.Context) error {
	m.Content = strings.TrimSpace(m.Content)
	if m.Content == "" {
		return fmt.Errorf("message content is required")
	}
	if m.ConversationID == 0 {
		return fmt.Errorf("conversation is required")
	}
	if m.SenderID == 0 {
		return fmt.Errorf("message sender is required")
	}

	conversation, err := model.Find[Conversation](ctx, m.ConversationID)
	if err != nil {
		return fmt.Errorf("conversation is invalid: %w", err)
	}
	if m.SenderID != conversation.ParticipantOneID && m.SenderID != conversation.ParticipantTwoID {
		return fmt.Errorf("message sender must belong to the conversation")
	}

	return nil
}
