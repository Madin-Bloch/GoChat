package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestNewMessagesStartWithoutDeliveryOrSeenReceipts(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, sender, recipient)

	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "Hello"}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("delivered_at", nil).
		AssertJSONPath("seen_at", nil)

	client.ActingAs(&sender).
		GetJSON("/api/conversations/"+formatID(conversation.ID)+"/messages").
		AssertOK().
		AssertJSONPath("data.0.delivered_at", nil).
		AssertJSONPath("data.0.seen_at", nil)

	broadcasts.AssertBroadcasted(func(event events.MessageCreated, _ broadcasttest.Broadcast) bool {
		return event.DeliveredAt == nil && event.SeenAt == nil
	})
}

func TestSenderCannotAcknowledgeOwnMessageAsDeliveredOrSeen(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, sender, recipient)

	ownMessage := createMessageForTest(t, client, conversation, sender, "Sender only")

	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/delivered", nil).
		AssertOK().
		AssertJSONCount("delivered_ids", 0)

	client.ActingAs(&sender).
		PostJSON("/api/conversations/delivered", nil).
		AssertOK().
		AssertJSONPath("delivered_count", 0)

	client.ActingAs(&sender).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertOK()

	stored, err := model.Find[models.Message](client.Context(), ownMessage.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.DeliveredAt != nil || stored.SeenAt != nil {
		t.Fatalf("expected sender's own message to stay undelivered and unseen, got delivered_at=%v seen_at=%v", stored.DeliveredAt, stored.SeenAt)
	}

	broadcasts.AssertNotBroadcasted[events.MessagesDelivered]()
	broadcasts.AssertNotBroadcasted[events.MessagesSeen]()
}

func TestMarkingConversationDeliveredUpdatesRecipientMessagesAndBroadcasts(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, sender, recipient)

	m1 := createMessageForTest(t, client, conversation, sender, "Secret 1")
	m2 := createMessageForTest(t, client, conversation, sender, "Secret 2")
	own := createMessageForTest(t, client, conversation, recipient, "Recipient own")

	client.ActingAs(&recipient).
		WithHeader("X-Socket-ID", "111.222").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/delivered", nil).
		AssertOK().
		AssertJSONPath("conversation_id", conversation.ID).
		AssertJSONPath("delivered_ids.0", m1.ID).
		AssertJSONPath("delivered_ids.1", m2.ID)

	updated1, err := model.Find[models.Message](client.Context(), m1.ID)
	if err != nil {
		t.Fatal(err)
	}
	updated2, err := model.Find[models.Message](client.Context(), m2.ID)
	if err != nil {
		t.Fatal(err)
	}
	updatedOwn, err := model.Find[models.Message](client.Context(), own.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updated1.DeliveredAt == nil || updated1.SeenAt != nil {
		t.Fatalf("expected m1 delivered_at set and seen_at nil, got delivered_at=%v seen_at=%v", updated1.DeliveredAt, updated1.SeenAt)
	}
	if updated2.DeliveredAt == nil || updated2.SeenAt != nil {
		t.Fatalf("expected m2 delivered_at set and seen_at nil, got delivered_at=%v seen_at=%v", updated2.DeliveredAt, updated2.SeenAt)
	}
	if updatedOwn.DeliveredAt != nil || updatedOwn.SeenAt != nil {
		t.Fatalf("expected recipient's own message to remain undelivered by recipient, got delivered_at=%v", updatedOwn.DeliveredAt)
	}

	// Unread count remains intact because delivery does not mark messages as seen.
	client.ActingAs(&recipient).
		GetJSON("/api/conversations").
		AssertOK().
		AssertJSONPath("0.unread_count", 2)

	broadcasts.AssertBroadcastedTimes[events.MessagesDelivered](1)
	recorded := broadcasts.Broadcasted[events.MessagesDelivered]()
	ev := recorded[0].Event.(events.MessagesDelivered)
	if ev.ConversationID != conversation.ID || len(ev.MessageIDs) != 2 || ev.MessageIDs[0] != m1.ID || ev.MessageIDs[1] != m2.ID {
		t.Fatalf("unexpected MessagesDelivered event: %+v", ev)
	}
	if recorded[0].Name != "messages.delivered" ||
		recorded[0].Socket != "111.222" ||
		len(recorded[0].Channels) != 1 ||
		recorded[0].Channels[0] != broadcast.Private("conversations."+formatID(conversation.ID)) {
		t.Fatalf("unexpected MessagesDelivered broadcast metadata: %+v", recorded[0])
	}
	if recorded[0].Payload()["content"] != nil {
		t.Fatalf("expected no message content in receipt broadcast payload, got %v", recorded[0].Payload()["content"])
	}

	// Idempotent repeat call preserves delivered_at and emits no duplicate broadcast.
	firstDeliveredAt := *updated1.DeliveredAt
	client.Travel(10 * time.Second)
	client.ActingAs(&recipient).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/delivered", nil).
		AssertOK().
		AssertJSONCount("delivered_ids", 0)
	broadcasts.AssertBroadcastedTimes[events.MessagesDelivered](1)

	afterRepeat, err := model.Find[models.Message](client.Context(), m1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !afterRepeat.DeliveredAt.Equal(firstDeliveredAt) {
		t.Fatalf("expected delivered_at to remain %v, got %v", firstDeliveredAt, afterRepeat.DeliveredAt)
	}
}

func TestMarkingAllConversationsDeliveredAcrossMultipleChats(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	alice := client.Create(factories.User)
	bob := client.Create(factories.User)
	carol := client.Create(factories.User)

	aliceBob := createConversationForTest(t, client, alice, bob)
	bobCarol := createConversationForTest(t, client, bob, carol)

	m1 := createMessageForTest(t, client, aliceBob, alice, "Alice 1")
	m2 := createMessageForTest(t, client, aliceBob, alice, "Alice 2")
	_ = createMessageForTest(t, client, aliceBob, bob, "Bob own")
	m3 := createMessageForTest(t, client, bobCarol, carol, "Carol 1")

	client.ActingAs(&bob).
		PostJSON("/api/conversations/delivered", nil).
		AssertOK().
		AssertJSONPath("delivered_count", 3)

	broadcasts.AssertBroadcastedTimes[events.MessagesDelivered](2)
	broadcasts.AssertBroadcasted(func(ev events.MessagesDelivered, _ broadcasttest.Broadcast) bool {
		return ev.ConversationID == aliceBob.ID && len(ev.MessageIDs) == 2 && ev.MessageIDs[0] == m1.ID && ev.MessageIDs[1] == m2.ID
	})
	broadcasts.AssertBroadcasted(func(ev events.MessagesDelivered, _ broadcasttest.Broadcast) bool {
		return ev.ConversationID == bobCarol.ID && len(ev.MessageIDs) == 1 && ev.MessageIDs[0] == m3.ID
	})
}

func TestMarkingConversationReadSetsSeenAndDeliveredTimestampsAndPersistsAfterReLogin(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)

	plainPassword := "password123"
	hashed, err := hash.Make(client.Context(), plainPassword)
	if err != nil {
		t.Fatal(err)
	}
	sender.Password = hashed
	if err := model.Save(client.Context(), &sender); err != nil {
		t.Fatal(err)
	}

	conversation := createConversationForTest(t, client, sender, recipient)
	m1 := createMessageForTest(t, client, conversation, sender, "Delivered first")

	client.ActingAs(&recipient).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/delivered", nil).
		AssertOK()

	deliveredM1, err := model.Find[models.Message](client.Context(), m1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deliveredM1.DeliveredAt == nil {
		t.Fatal("expected m1 delivered_at to be set")
	}
	initialDeliveredAt := *deliveredM1.DeliveredAt

	client.Travel(5 * time.Second)
	m2 := createMessageForTest(t, client, conversation, sender, "Seen directly")

	client.ActingAs(&recipient).
		WithHeader("X-Socket-ID", "222.333").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertOK()

	seen1, err := model.Find[models.Message](client.Context(), m1.ID)
	if err != nil {
		t.Fatal(err)
	}
	seen2, err := model.Find[models.Message](client.Context(), m2.ID)
	if err != nil {
		t.Fatal(err)
	}

	if seen1.DeliveredAt == nil || !seen1.DeliveredAt.Equal(initialDeliveredAt) {
		t.Fatalf("expected m1 delivered_at to be preserved (%v), got %v", initialDeliveredAt, seen1.DeliveredAt)
	}
	if seen1.SeenAt == nil {
		t.Fatal("expected m1 seen_at to be set")
	}
	initialSeenAt := *seen1.SeenAt
	if seen2.DeliveredAt == nil || seen2.SeenAt == nil {
		t.Fatalf("expected m2 delivered_at and seen_at to both be set, got delivered_at=%v seen_at=%v", seen2.DeliveredAt, seen2.SeenAt)
	}

	broadcasts.AssertBroadcastedTimes[events.MessagesSeen](1)
	seenBroadcasts := broadcasts.Broadcasted[events.MessagesSeen]()
	ev := seenBroadcasts[0].Event.(events.MessagesSeen)
	if ev.ConversationID != conversation.ID || len(ev.MessageIDs) != 2 || ev.MessageIDs[0] != m1.ID || ev.MessageIDs[1] != m2.ID {
		t.Fatalf("unexpected MessagesSeen event: %+v", ev)
	}
	if seenBroadcasts[0].Name != "messages.seen" || seenBroadcasts[0].Socket != "222.333" {
		t.Fatalf("unexpected MessagesSeen broadcast metadata: %+v", seenBroadcasts[0])
	}
	if seenBroadcasts[0].Payload()["content"] != nil {
		t.Fatalf("expected no message content in seen broadcast payload, got %v", seenBroadcasts[0].Payload()["content"])
	}

	// Re-reading already seen messages preserves seen_at and emits no duplicate broadcast.
	client.Travel(10 * time.Second)
	client.ActingAs(&recipient).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertOK()
	broadcasts.AssertBroadcastedTimes[events.MessagesSeen](1)

	afterRepeat, err := model.Find[models.Message](client.Context(), m1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !afterRepeat.SeenAt.Equal(initialSeenAt) {
		t.Fatalf("expected seen_at to remain %v, got %v", initialSeenAt, afterRepeat.SeenAt)
	}

	// Sender logs out and back in, confirming receipts persist across page refresh / re-login.
	client.ActingAs(&sender).Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Post("/login", url.Values{
		"email":    {sender.Email},
		"password": {plainPassword},
		"remember": {"false"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&sender)

	client.GetJSON("/api/conversations/"+formatID(conversation.ID)+"/messages").
		AssertOK().
		AssertJSONPath("data.0.id", m1.ID).
		AssertJSONPath("data.0.delivered_at", initialDeliveredAt.UTC().Format(time.RFC3339Nano)).
		AssertJSONPath("data.0.seen_at", initialSeenAt.UTC().Format(time.RFC3339Nano)).
		AssertJSONPath("data.1.id", m2.ID)
}

func TestShowingConversationAlsoMarksMessagesAsSeenAndBroadcasts(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, sender, recipient)
	message := createMessageForTest(t, client, conversation, sender, "Open me")

	client.ActingAs(&recipient).
		GetJSON("/api/conversations/"+formatID(conversation.ID)).
		AssertOK().
		AssertJSONPath("unread_count", 0)

	updated, err := model.Find[models.Message](client.Context(), message.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.DeliveredAt == nil || updated.SeenAt == nil {
		t.Fatalf("expected Show to mark message delivered and seen, got delivered_at=%v seen_at=%v", updated.DeliveredAt, updated.SeenAt)
	}

	broadcasts.AssertBroadcastedTimes[events.MessagesSeen](1)
}

func TestMultipleSessionsDoNotCorruptReceiptState(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	sender := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, sender, recipient)

	msg := createMessageForTest(t, client, conversation, sender, "Multi-tab")

	// Two recipient sessions acknowledge delivery; only the first updates and broadcasts.
	client.ActingAs(&recipient).
		WithHeader("X-Socket-ID", "100.1").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/delivered", nil).
		AssertOK().
		AssertJSONCount("delivered_ids", 1)

	client.ActingAs(&recipient).
		WithHeader("X-Socket-ID", "100.2").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/delivered", nil).
		AssertOK().
		AssertJSONCount("delivered_ids", 0)

	// Two recipient sessions mark conversation read; only the first updates and broadcasts.
	client.ActingAs(&recipient).
		WithHeader("X-Socket-ID", "100.2").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertOK()

	client.ActingAs(&recipient).
		WithHeader("X-Socket-ID", "100.1").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/read", nil).
		AssertOK()

	stored, err := model.Find[models.Message](client.Context(), msg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.DeliveredAt == nil || stored.SeenAt == nil {
		t.Fatalf("expected delivered_at and seen_at to be set, got delivered_at=%v seen_at=%v", stored.DeliveredAt, stored.SeenAt)
	}

	broadcasts.AssertBroadcastedTimes[events.MessagesDelivered](1)
	broadcasts.AssertBroadcastedTimes[events.MessagesSeen](1)
	if broadcasts.Broadcasted[events.MessagesDelivered]()[0].Socket != "100.1" {
		t.Fatalf("expected delivered broadcast to exclude socket 100.1, got %q", broadcasts.Broadcasted[events.MessagesDelivered]()[0].Socket)
	}
	if broadcasts.Broadcasted[events.MessagesSeen]()[0].Socket != "100.2" {
		t.Fatalf("expected seen broadcast to exclude socket 100.2, got %q", broadcasts.Broadcasted[events.MessagesSeen]()[0].Socket)
	}
}

func TestDeliveryReceiptEndpointsRejectGuestsAndNonParticipants(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	outside := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)
	msg := createMessageForTest(t, client, conversation, first, "Private")

	client.PostJSON("/api/conversations/delivered", nil).AssertUnauthorized()
	client.PostJSON("/api/conversations/"+formatID(conversation.ID)+"/delivered", nil).AssertUnauthorized()

	client.ActingAs(&outside).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/delivered", nil).
		AssertStatus(http.StatusNotFound)

	stored, err := model.Find[models.Message](client.Context(), msg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.DeliveredAt != nil || stored.SeenAt != nil {
		t.Fatalf("expected non-participant request to leave receipts untouched, got delivered_at=%v seen_at=%v", stored.DeliveredAt, stored.SeenAt)
	}
	broadcasts.AssertNotBroadcasted[events.MessagesDelivered]()
}
