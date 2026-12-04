package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
)

type Conversation struct {
	ID               int64     `json:"id"`
	ParticipantOneID int64     `json:"participant_one_id"`
	ParticipantTwoID int64     `json:"participant_two_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	ParticipantOne *User     `json:"participant_one,omitzero" model:"belongs_to,foreign_key=participant_one_id"`
	ParticipantTwo *User     `json:"participant_two,omitzero" model:"belongs_to,foreign_key=participant_two_id"`
	Messages       []Message `json:"messages,omitzero" model:"has_many"`
}

func (c *Conversation) Creating(context.Context) error {
	return c.normalizeParticipants()
}

func (c *Conversation) Updating(_ context.Context, values db.Values) error {
	if participantOneID, ok := values["participant_one_id"].(int64); ok {
		c.ParticipantOneID = participantOneID
	}
	if participantTwoID, ok := values["participant_two_id"].(int64); ok {
		c.ParticipantTwoID = participantTwoID
	}

	if err := c.normalizeParticipants(); err != nil {
		return err
	}

	values["participant_one_id"] = c.ParticipantOneID
	values["participant_two_id"] = c.ParticipantTwoID

	return nil
}

func (c *Conversation) normalizeParticipants() error {
	if c.ParticipantOneID == 0 || c.ParticipantTwoID == 0 {
		return fmt.Errorf("both conversation participants are required")
	}
	if c.ParticipantOneID == c.ParticipantTwoID {
		return fmt.Errorf("a conversation requires two different users")
	}
	if c.ParticipantOneID > c.ParticipantTwoID {
		c.ParticipantOneID, c.ParticipantTwoID = c.ParticipantTwoID, c.ParticipantOneID
	}

	return nil
}

func (c Conversation) OtherParticipantID(userID int64) int64 {
	if c.ParticipantOneID == userID {
		return c.ParticipantTwoID
	}
	return c.ParticipantOneID
}
