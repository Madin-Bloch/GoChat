package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"

	"app/database/factories"
	"app/events"
	"app/tests"
)

func TestParticipantCanBroadcastTypingStartAndStop(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	jay := client.Create(factories.User)
	recipient := client.Create(factories.User)
	conversation := createConversationForTest(t, client, jay, recipient)

	client.ActingAs(&jay).
		WithHeader("X-Socket-ID", "55.66").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/typing", map[string]any{"is_typing": true}).
		AssertOK().
		AssertJSONPath("conversation_id", conversation.ID).
		AssertJSONPath("is_typing", true)

	client.ActingAs(&jay).
		WithHeader("X-Socket-ID", "55.66").
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/typing", map[string]any{"is_typing": false}).
		AssertOK().
		AssertJSONPath("conversation_id", conversation.ID).
		AssertJSONPath("is_typing", false)

	broadcasts.AssertBroadcastedTimes[events.TypingStatusUpdated](2)
	recorded := broadcasts.Broadcasted[events.TypingStatusUpdated]()

	start := recorded[0].Event.(events.TypingStatusUpdated)
	if start.ConversationID != conversation.ID || start.UserID != jay.ID || start.Name != jay.Name || !start.IsTyping {
		t.Fatalf("unexpected start TypingStatusUpdated event: %+v", start)
	}
	if recorded[0].Name != "typing.updated" ||
		recorded[0].Socket != "55.66" ||
		len(recorded[0].Channels) != 1 ||
		recorded[0].Channels[0] != broadcast.Private("conversations."+formatID(conversation.ID)) {
		t.Fatalf("unexpected typing broadcast metadata: %+v", recorded[0])
	}

	stop := recorded[1].Event.(events.TypingStatusUpdated)
	if stop.ConversationID != conversation.ID || stop.UserID != jay.ID || stop.IsTyping {
		t.Fatalf("unexpected stop TypingStatusUpdated event: %+v", stop)
	}
}

func TestTypingRejectsGuestsOutsidersAndInvalidPayloads(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	outside := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	client.PostJSON("/api/conversations/"+formatID(conversation.ID)+"/typing", map[string]any{"is_typing": true}).
		AssertUnauthorized()

	client.ActingAs(&outside).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/typing", map[string]any{"is_typing": true}).
		AssertStatus(http.StatusNotFound)

	client.ActingAs(&first).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/typing", map[string]any{}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.is_typing", []any{"The is typing field is required."})

	broadcasts.AssertNotBroadcasted[events.TypingStatusUpdated]()
}
