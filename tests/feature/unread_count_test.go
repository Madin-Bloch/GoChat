package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/tests"
)

func TestSendingMessageIncrementsRecipientUnreadCountAndBroadcasts(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, sender, recipient)

	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "First unread"}).
		AssertStatus(http.StatusCreated)

	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "Second unread"}).
		AssertStatus(http.StatusCreated)

	client.AssertDatabaseHas("conversation_unread_counts", db.Values{
		"conversation_id": conversation.ID,
		"user_id":         recipient.ID,
		"unread_count":    int64(2),
	})
	client.AssertDatabaseMissing("conversation_unread_counts", db.Values{
		"conversation_id": conversation.ID,
		"user_id":         sender.ID,
	})

	client.ActingAs(&recipient).
		GetJSON("/api/conversations").
		AssertOK().
		AssertJSONPath("0.id", conversation.ID).
		AssertJSONPath("0.unread_count", 2)

	client.ActingAs(&sender).
		GetJSON("/api/conversations").
		AssertOK().
		AssertJSONPath("0.id", conversation.ID).
		AssertJSONPath("0.unread_count", 0)

	broadcasts.AssertBroadcastedTimes[events.UnreadCountUpdated](2)
	recorded := broadcasts.Broadcasted[events.UnreadCountUpdated]()
	firstEvent := recorded[0].Event.(events.UnreadCountUpdated)
	secondEvent := recorded[1].Event.(events.UnreadCountUpdated)
	if firstEvent.UserID != recipient.ID || firstEvent.ConversationID != conversation.ID || firstEvent.UnreadCount != 1 {
		t.Fatalf("unexpected first UnreadCountUpdated event: %+v", firstEvent)
	}
	if secondEvent.UserID != recipient.ID || secondEvent.ConversationID != conversation.ID || secondEvent.UnreadCount != 2 {
		t.Fatalf("unexpected second UnreadCountUpdated event: %+v", secondEvent)
	}
	if recorded[1].Name != "unread.updated" ||
		len(recorded[1].Channels) != 1 ||
		recorded[1].Channels[0] != broadcast.Private("users."+formatID(recipient.ID)) {
		t.Fatalf("unexpected UnreadCountUpdated broadcast target: name=%q channels=%v", recorded[1].Name, recorded[1].Channels)
	}
}

func TestUnreadCountsAreTrackedSeparatelyPerConversationAndUser(t *testing.T) {
	client := tests.New(t)
	alice := client.Create(factories.User)
	bob := client.Create(factories.User)
	carol := client.Create(factories.User)

	aliceBob := createConversationForTest(t, client, alice, bob)
	bobCarol := createConversationForTest(t, client, bob, carol)

	client.ActingAs(&alice).
		PostJSON("/api/conversations/"+formatID(aliceBob.ID)+"/messages", map[string]any{"content": "Hey Bob 1"}).
		AssertStatus(http.StatusCreated)
	client.ActingAs(&alice).
		PostJSON("/api/conversations/"+formatID(aliceBob.ID)+"/messages", map[string]any{"content": "Hey Bob 2"}).
		AssertStatus(http.StatusCreated)
	client.ActingAs(&carol).
		PostJSON("/api/conversations/"+formatID(bobCarol.ID)+"/messages", map[string]any{"content": "Hi Bob"}).
		AssertStatus(http.StatusCreated)

	// Bob sending a message does not count as unread for Bob and only increments Alice's count.
	client.ActingAs(&bob).
		PostJSON("/api/conversations/"+formatID(aliceBob.ID)+"/messages", map[string]any{"content": "Reply to Alice"}).
		AssertStatus(http.StatusCreated)

	client.AssertDatabaseHas("conversation_unread_counts", db.Values{
		"conversation_id": aliceBob.ID,
		"user_id":         bob.ID,
		"unread_count":    int64(2),
	})
	client.AssertDatabaseHas("conversation_unread_counts", db.Values{
		"conversation_id": bobCarol.ID,
		"user_id":         bob.ID,
		"unread_count":    int64(1),
	})
	client.AssertDatabaseHas("conversation_unread_counts", db.Values{
		"conversation_id": aliceBob.ID,
		"user_id":         alice.ID,
		"unread_count":    int64(1),
	})
}

func TestMarkingConversationReadResetsCountAndBroadcastsToOtherSessions(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, sender, recipient)

	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "Unread 1"}).
		AssertStatus(http.StatusCreated)
	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "Unread 2"}).
		AssertStatus(http.StatusCreated)

	client.ActingAs(&recipient).
		WithHeader("X-Socket-ID", "111.222").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertOK().
		AssertJSONPath("conversation_id", conversation.ID).
		AssertJSONPath("unread_count", 0)

	client.AssertDatabaseHas("conversation_unread_counts", db.Values{
		"conversation_id": conversation.ID,
		"user_id":         recipient.ID,
		"unread_count":    int64(0),
	})

	// Total UnreadCountUpdated broadcasts: 2 increments + 1 reset.
	broadcasts.AssertBroadcastedTimes[events.UnreadCountUpdated](3)
	recorded := broadcasts.Broadcasted[events.UnreadCountUpdated]()
	resetBroadcast := recorded[2]
	resetEvent := resetBroadcast.Event.(events.UnreadCountUpdated)
	if resetEvent.UserID != recipient.ID || resetEvent.ConversationID != conversation.ID || resetEvent.UnreadCount != 0 {
		t.Fatalf("unexpected reset UnreadCountUpdated event: %+v", resetEvent)
	}
	if resetBroadcast.Socket != "111.222" {
		t.Fatalf("expected reset broadcast to exclude originating socket 111.222, got %q", resetBroadcast.Socket)
	}

	// Calling read again when already 0 does not emit another broadcast.
	client.ActingAs(&recipient).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertOK()
	broadcasts.AssertBroadcastedTimes[events.UnreadCountUpdated](3)
}

func TestShowingConversationResetsUnreadCountAndBroadcasts(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, sender, recipient)

	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "Hello"}).
		AssertStatus(http.StatusCreated)

	client.ActingAs(&recipient).
		GetJSON("/api/conversations/"+formatID(conversation.ID)).
		AssertOK().
		AssertJSONPath("id", conversation.ID).
		AssertJSONPath("unread_count", 0)

	client.AssertDatabaseHas("conversation_unread_counts", db.Values{
		"conversation_id": conversation.ID,
		"user_id":         recipient.ID,
		"unread_count":    int64(0),
	})
	broadcasts.AssertBroadcastedTimes[events.UnreadCountUpdated](2)
}

func TestUnreadCountsPersistAcrossReLoginAndExistingConversationLookup(t *testing.T) {
	client := tests.New(t)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)

	plainPassword := "password123"
	hashed, err := hash.Make(client.Context(), plainPassword)
	if err != nil {
		t.Fatal(err)
	}
	recipient.Password = hashed
	if err := model.Save(client.Context(), &recipient); err != nil {
		t.Fatal(err)
	}

	conversation := createConversationForTest(t, client, sender, recipient)

	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "While away 1"}).
		AssertStatus(http.StatusCreated)
	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "While away 2"}).
		AssertStatus(http.StatusCreated)

	client.ActingAs(&recipient).Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Post("/login", url.Values{
		"email":    {recipient.Email},
		"password": {plainPassword},
		"remember": {"false"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&recipient)

	client.GetJSON("/api/conversations").
		AssertOK().
		AssertJSONPath("0.id", conversation.ID).
		AssertJSONPath("0.unread_count", 2)

	client.PostJSON("/api/conversations", map[string]any{"user_id": sender.ID}).
		AssertOK().
		AssertJSONPath("id", conversation.ID).
		AssertJSONPath("unread_count", 2)
}

func TestMarkConversationReadRejectsGuestsAndNonParticipants(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	outside := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	client.PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertUnauthorized()

	client.ActingAs(&outside).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertStatus(http.StatusNotFound)
}
