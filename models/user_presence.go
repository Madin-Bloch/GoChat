package models

import "time"

type UserPresence struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	ClientID     string    `json:"client_id"`
	LastActiveAt time.Time `json:"last_active_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
