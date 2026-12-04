package actions

import (
	"context"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

const PresenceTTL = 60 * time.Second

type PresenceState struct {
	IsOnline   bool       `json:"is_online"`
	LastSeenAt *time.Time `json:"last_seen_at"`
}

type presenceRow struct {
	UserID       int64     `db:"user_id"`
	LastActiveAt time.Time `db:"last_active_at"`
}

type userLastSeenRow struct {
	ID         int64      `db:"id"`
	LastSeenAt *time.Time `db:"last_seen_at"`
}

func TouchPresence(ctx context.Context, userID int64, clientID string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		cutoff := now.Add(-PresenceTTL)

		if _, err := db.Table("user_presences").
			WhereEq("user_id", userID).
			WhereLt("last_active_at", cutoff).
			Delete(ctx); err != nil {
			return err
		}

		wasOnline, err := db.Table("user_presences").
			WhereEq("user_id", userID).
			WhereGe("last_active_at", cutoff).
			Exists(ctx)
		if err != nil {
			return err
		}

		if _, err := db.Table("user_presences").UpsertSet(ctx,
			[]db.Values{{
				"user_id":        userID,
				"client_id":      clientID,
				"last_active_at": now,
				"created_at":     now,
				"updated_at":     now,
			}},
			[]string{"user_id", "client_id"},
			db.Values{
				"last_active_at": now,
				"updated_at":     now,
			},
		); err != nil {
			return err
		}

		if _, err := db.Table("users").
			WhereEq("id", userID).
			Update(ctx, db.Values{
				"last_seen_at": now,
				"updated_at":   now,
			}); err != nil {
			return err
		}

		if wasOnline {
			return nil
		}

		targets, err := presenceBroadcastTargets(ctx, userID)
		if err != nil {
			return err
		}

		return event.Dispatch(broadcast.ToOthers(ctx), events.UserPresenceUpdated{
			UserID:        userID,
			IsOnline:      true,
			LastSeenAt:    &now,
			TargetUserIDs: targets,
		})
	})
}

func LeavePresence(ctx context.Context, userID int64, clientID string) error {
	return leavePresence(ctx, userID, clientID, false)
}

func LeaveAllPresence(ctx context.Context, userID int64) error {
	return leavePresence(ctx, userID, "", true)
}

func leavePresence(ctx context.Context, userID int64, clientID string, all bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		cutoff := now.Add(-PresenceTTL)

		wasOnline, err := db.Table("user_presences").
			WhereEq("user_id", userID).
			WhereGe("last_active_at", cutoff).
			Exists(ctx)
		if err != nil {
			return err
		}

		if _, err := db.Table("user_presences").
			WhereEq("user_id", userID).
			WhereLt("last_active_at", cutoff).
			Delete(ctx); err != nil {
			return err
		}

		if all {
			if _, err := db.Table("user_presences").
				WhereEq("user_id", userID).
				Delete(ctx); err != nil {
				return err
			}
		} else if clientID != "" {
			if _, err := db.Table("user_presences").
				WhereEq("user_id", userID).
				WhereEq("client_id", clientID).
				Delete(ctx); err != nil {
				return err
			}
		}

		stillOnline, err := db.Table("user_presences").
			WhereEq("user_id", userID).
			WhereGe("last_active_at", cutoff).
			Exists(ctx)
		if err != nil {
			return err
		}

		if stillOnline || !wasOnline {
			return nil
		}

		if _, err := db.Table("users").
			WhereEq("id", userID).
			Update(ctx, db.Values{
				"last_seen_at": now,
				"updated_at":   now,
			}); err != nil {
			return err
		}

		targets, err := presenceBroadcastTargets(ctx, userID)
		if err != nil {
			return err
		}

		return event.Dispatch(broadcast.ToOthers(ctx), events.UserPresenceUpdated{
			UserID:        userID,
			IsOnline:      false,
			LastSeenAt:    &now,
			TargetUserIDs: targets,
		})
	})
}

func PruneExpiredPresences(ctx context.Context) (int64, error) {
	var offlineCount int64

	err := db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		cutoff := now.Add(-PresenceTTL)

		expiredRows, err := db.Table("user_presences").
			Select("user_id", "last_active_at").
			WhereLt("last_active_at", cutoff).
			Get[presenceRow](ctx)
		if err != nil {
			return err
		}
		if len(expiredRows) == 0 {
			return nil
		}

		latestByUser := make(map[int64]time.Time)
		userIDs := make([]int64, 0)
		for i := range expiredRows {
			row := expiredRows[i]
			prev, seen := latestByUser[row.UserID]
			if !seen {
				userIDs = append(userIDs, row.UserID)
				latestByUser[row.UserID] = row.LastActiveAt
			} else if row.LastActiveAt.After(prev) {
				latestByUser[row.UserID] = row.LastActiveAt
			}
		}

		if _, err := db.Table("user_presences").
			WhereLt("last_active_at", cutoff).
			Delete(ctx); err != nil {
			return err
		}

		stillOnlineIDs, err := db.Table("user_presences").
			WhereIn("user_id", userIDs).
			WhereGe("last_active_at", cutoff).
			Pluck[int64](ctx, "user_id")
		if err != nil {
			return err
		}

		stillOnline := make(map[int64]bool, len(stillOnlineIDs))
		for _, id := range stillOnlineIDs {
			stillOnline[id] = true
		}

		for _, uid := range userIDs {
			if stillOnline[uid] {
				continue
			}

			lastSeen := latestByUser[uid]
			if _, err := db.Table("users").
				WhereEq("id", uid).
				Update(ctx, db.Values{
					"last_seen_at": lastSeen,
					"updated_at":   now,
				}); err != nil {
				return err
			}

			targets, err := presenceBroadcastTargets(ctx, uid)
			if err != nil {
				return err
			}

			if err := event.Dispatch(ctx, events.UserPresenceUpdated{
				UserID:        uid,
				IsOnline:      false,
				LastSeenAt:    &lastSeen,
				TargetUserIDs: targets,
			}); err != nil {
				return err
			}

			offlineCount++
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return offlineCount, nil
}

func PresenceStatesForUsers(ctx context.Context, userIDs []int64) (map[int64]PresenceState, error) {
	unique := make([]int64, 0, len(userIDs))
	seen := make(map[int64]bool, len(userIDs))
	for _, id := range userIDs {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}

	states := make(map[int64]PresenceState, len(unique))
	if len(unique) == 0 {
		return states, nil
	}

	users, err := db.Table("users").
		Select("id", "last_seen_at").
		WhereIn("id", unique).
		Get[userLastSeenRow](ctx)
	if err != nil {
		return nil, err
	}
	for i := range users {
		states[users[i].ID] = PresenceState{
			IsOnline:   false,
			LastSeenAt: users[i].LastSeenAt,
		}
	}

	cutoff := date.Now(ctx).Add(-PresenceTTL)
	activeRows, err := db.Table("user_presences").
		Select("user_id", "last_active_at").
		WhereIn("user_id", unique).
		WhereGe("last_active_at", cutoff).
		Get[presenceRow](ctx)
	if err != nil {
		return nil, err
	}

	for i := range activeRows {
		row := activeRows[i]
		state := states[row.UserID]
		state.IsOnline = true
		if state.LastSeenAt == nil || row.LastActiveAt.After(*state.LastSeenAt) {
			t := row.LastActiveAt
			state.LastSeenAt = &t
		}
		states[row.UserID] = state
	}

	return states, nil
}

func presenceBroadcastTargets(ctx context.Context, userID int64) ([]int64, error) {
	conversations, err := model.Query[models.Conversation]().
		WhereGroup(func(q *model.Builder[models.Conversation]) *model.Builder[models.Conversation] {
			return q.WhereEq("participant_one_id", userID).OrWhereEq("participant_two_id", userID)
		}).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	targets := make([]int64, 0, len(conversations)+1)
	targets = append(targets, userID)
	for i := range conversations {
		targets = append(targets, conversations[i].OtherParticipantID(userID))
	}

	return targets, nil
}
