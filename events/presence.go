package events

import (
	"fmt"
	"time"

	"go.laravel.com/broadcast"
)

type UserPresenceUpdated struct {
	UserID        int64      `json:"user_id"`
	IsOnline      bool       `json:"is_online"`
	LastSeenAt    *time.Time `json:"last_seen_at"`
	TargetUserIDs []int64    `json:"-"`
}

func (UserPresenceUpdated) BroadcastAs() string {
	return "presence.updated"
}

func (e UserPresenceUpdated) BroadcastOn() []broadcast.Channel {
	if len(e.TargetUserIDs) == 0 {
		return nil
	}

	channels := make([]broadcast.Channel, 0, len(e.TargetUserIDs))
	seen := make(map[int64]bool, len(e.TargetUserIDs))
	for _, id := range e.TargetUserIDs {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		channels = append(channels, broadcast.Private(fmt.Sprintf("users.%d", id)))
	}

	return channels
}

func (UserPresenceUpdated) BroadcastNow() bool {
	return true
}
