package feature_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestUserHeartbeatMarksUserOnlineAndBroadcastsOnlyToConversationPartners(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	partner := client.Create(factories.User)
	outsider := client.Create(factories.User)
	conversation := createConversationForTest(t, client, user, partner)

	client.FreezeSecond()
	now := time.Now().UTC()

	client.ActingAs(&user).
		WithHeader("X-Socket-ID", "10.1").
		PostJSON("/api/presence/heartbeat", map[string]any{"client_id": "tab-1"}).
		AssertOK().
		AssertJSONPath("is_online", true)

	client.AssertDatabaseHas("user_presences", db.Values{
		"user_id":   user.ID,
		"client_id": "tab-1",
	})

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.LastSeenAt == nil || stored.LastSeenAt.Before(now.Add(-time.Second)) {
		t.Fatalf("expected user last_seen_at to be updated, got %v", stored.LastSeenAt)
	}

	client.ActingAs(&partner).
		GetJSON("/api/conversations").
		AssertOK().
		AssertJSONPath("0.id", conversation.ID).
		AssertJSONPath("0.participant_one.is_online", true)

	client.ActingAs(&partner).
		GetJSON("/api/users?q="+url.QueryEscape(user.Email)).
		AssertOK().
		AssertJSONPath("0.id", user.ID).
		AssertJSONPath("0.is_online", true)

	broadcasts.AssertBroadcastedTimes[events.UserPresenceUpdated](1)
	recorded := broadcasts.Broadcasted[events.UserPresenceUpdated]()
	ev := recorded[0].Event.(events.UserPresenceUpdated)
	if ev.UserID != user.ID || !ev.IsOnline || ev.LastSeenAt == nil {
		t.Fatalf("unexpected UserPresenceUpdated event: %+v", ev)
	}
	if recorded[0].Name != "presence.updated" || recorded[0].Socket != "10.1" {
		t.Fatalf("unexpected broadcast metadata: %+v", recorded[0])
	}
	if !slices.Contains(recorded[0].Channels, broadcast.Private("users."+formatID(partner.ID))) {
		t.Fatalf("expected broadcast to partner channel, got %v", recorded[0].Channels)
	}
	if slices.Contains(recorded[0].Channels, broadcast.Private("users."+formatID(outsider.ID))) {
		t.Fatalf("expected outsider channel not to receive presence broadcast, got %v", recorded[0].Channels)
	}
}

func TestMultipleTabsKeepUserOnlineUntilLastTabLeaves(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	partner := client.Create(factories.User)
	_ = createConversationForTest(t, client, user, partner)

	client.ActingAs(&user).
		WithHeader("X-Socket-ID", "10.1").
		PostJSON("/api/presence/heartbeat", map[string]any{"client_id": "tab-1"}).
		AssertOK()

	client.ActingAs(&user).
		WithHeader("X-Socket-ID", "10.2").
		PostJSON("/api/presence/heartbeat", map[string]any{"client_id": "tab-2"}).
		AssertOK()

	// Second tab coming online should not emit a duplicate online broadcast.
	broadcasts.AssertBroadcastedTimes[events.UserPresenceUpdated](1)

	// Closing tab-1 leaves tab-2 active, so user stays online.
	client.ActingAs(&user).
		WithHeader("X-Socket-ID", "10.1").
		PostJSON("/api/presence/offline", map[string]any{"client_id": "tab-1"}).
		AssertOK()

	broadcasts.AssertBroadcastedTimes[events.UserPresenceUpdated](1)
	client.ActingAs(&partner).
		GetJSON("/api/conversations").
		AssertOK().
		AssertJSONPath("0.participant_one.is_online", true)

	// Closing the last tab marks the user offline and broadcasts the update.
	client.Travel(15 * time.Second)
	client.ActingAs(&user).
		WithHeader("X-Socket-ID", "10.2").
		PostJSON("/api/presence/offline", map[string]any{"client_id": "tab-2"}).
		AssertOK().
		AssertJSONPath("is_online", false)

	broadcasts.AssertBroadcastedTimes[events.UserPresenceUpdated](2)
	recorded := broadcasts.Broadcasted[events.UserPresenceUpdated]()
	offlineEvent := recorded[1].Event.(events.UserPresenceUpdated)
	if offlineEvent.UserID != user.ID || offlineEvent.IsOnline || offlineEvent.LastSeenAt == nil {
		t.Fatalf("unexpected offline event: %+v", offlineEvent)
	}

	client.ActingAs(&partner).
		GetJSON("/api/conversations").
		AssertOK().
		AssertJSONPath("0.participant_one.is_online", false)
}

func TestExpiredPresenceHandlesNetworkDisconnectionAndUpdatesLastSeen(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	partner := client.Create(factories.User)
	_ = createConversationForTest(t, client, user, partner)

	client.FreezeSecond()
	client.ActingAs(&user).
		PostJSON("/api/presence/heartbeat", map[string]any{"client_id": "device-1"}).
		AssertOK()

	storedBefore, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedBefore.LastSeenAt == nil {
		t.Fatal("expected last_seen_at to be set after heartbeat")
	}
	lastActive := *storedBefore.LastSeenAt

	client.Travel(actions.PresenceTTL + 5*time.Second)

	// Even before the pruning tick runs, stale sessions no longer read as online.
	client.ActingAs(&partner).
		GetJSON("/api/conversations").
		AssertOK().
		AssertJSONPath("0.participant_one.is_online", false).
		AssertJSONPath("0.participant_one.last_seen_at", lastActive.UTC().Format(time.RFC3339Nano))

	if err := client.Tick("prune-expired-presences"); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("user_presences", db.Values{
		"user_id":   user.ID,
		"client_id": "device-1",
	})

	broadcasts.AssertBroadcastedTimes[events.UserPresenceUpdated](2)
	recorded := broadcasts.Broadcasted[events.UserPresenceUpdated]()
	expiredEvent := recorded[1].Event.(events.UserPresenceUpdated)
	if expiredEvent.UserID != user.ID || expiredEvent.IsOnline || expiredEvent.LastSeenAt == nil || !expiredEvent.LastSeenAt.Equal(lastActive) {
		t.Fatalf("expected offline broadcast with last active %v, got %+v", lastActive, expiredEvent)
	}
}

func TestLogoutRemovesClientPresenceWithoutAffectingOtherDevices(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	user := client.Create(factories.User)
	partner := client.Create(factories.User)
	_ = createConversationForTest(t, client, user, partner)

	client.ActingAs(&user).
		PostJSON("/api/presence/heartbeat", map[string]any{"client_id": "browser-1"}).
		AssertOK()
	client.ActingAs(&user).
		PostJSON("/api/presence/heartbeat", map[string]any{"client_id": "phone-1"}).
		AssertOK()

	// Logging out browser-1 leaves phone-1 online.
	client.ActingAs(&user).
		Post("/logout", url.Values{"client_id": {"browser-1"}}).
		AssertRedirect("/").
		AssertGuest()

	client.AssertDatabaseMissing("user_presences", db.Values{
		"user_id":   user.ID,
		"client_id": "browser-1",
	})
	client.AssertDatabaseHas("user_presences", db.Values{
		"user_id":   user.ID,
		"client_id": "phone-1",
	})
	broadcasts.AssertBroadcastedTimes[events.UserPresenceUpdated](1)

	// Logging out without a client_id clears remaining sessions for that user.
	client.ActingAs(&user).
		Post("/logout", nil).
		AssertRedirect("/").
		AssertGuest()

	client.AssertDatabaseMissing("user_presences", db.Values{
		"user_id": user.ID,
	})
	broadcasts.AssertBroadcastedTimes[events.UserPresenceUpdated](2)
}

func TestPresenceEndpointsRequireAuthenticationAndValidClientID(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/presence/heartbeat", map[string]any{"client_id": "tab-1"}).AssertUnauthorized()
	client.PostJSON("/api/presence/offline", map[string]any{"client_id": "tab-1"}).AssertUnauthorized()

	client.ActingAs(&user).
		PostJSON("/api/presence/heartbeat", map[string]any{"client_id": "   "}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.client_id", []any{"The client id field is required."})

	client.ActingAs(&user).
		PostJSON("/api/presence/offline", map[string]any{"client_id": ""}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.client_id", []any{"The client id field is required."})
}
