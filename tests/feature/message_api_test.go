package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestParticipantCanSendMessage(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	client.ActingAs(&first).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "Hello from the first user"}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("content", "Hello from the first user").
		AssertJSONPath("sender.id", first.ID)

	client.AssertDatabaseCount("messages", 1)
	broadcasts.AssertBroadcastedTimes[events.MessageCreated](1)
	broadcasts.AssertBroadcasted(func(event events.MessageCreated, b broadcasttest.Broadcast) bool {
		return event.ConversationID == conversation.ID &&
			event.Content == "Hello from the first user" &&
			event.Sender.ID == first.ID &&
			len(b.Channels) == 1 &&
			b.Channels[0] == broadcast.Private("conversations."+formatID(conversation.ID))
	})
}

func TestParticipantCanListMessagesChronologically(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	firstMessage := createMessageForTest(t, client, conversation, first, "First")
	secondMessage := createMessageForTest(t, client, conversation, second, "Second")

	client.ActingAs(&second).
		GetJSON("/api/conversations/"+formatID(conversation.ID)+"/messages").
		AssertOK().
		AssertJSONPath("per_page", 20).
		AssertJSONPath("total", 2).
		AssertJSONPath("data.0.id", firstMessage.ID).
		AssertJSONPath("data.0.sender.id", first.ID).
		AssertJSONPath("data.1.id", secondMessage.ID).
		AssertJSONPath("data.1.sender.id", second.ID)
}

func TestMessageListSupportsTwentyMessagesPerPage(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	for i := 0; i < 25; i++ {
		createMessageForTest(t, client, conversation, first, "Message "+formatID(int64(i)))
	}

	client.ActingAs(&first).
		GetJSON("/api/conversations/"+formatID(conversation.ID)+"/messages?page=1").
		AssertOK().
		AssertJSONCount("data", 20).
		AssertJSONPath("per_page", 20).
		AssertJSONPath("total", 25)

	client.ActingAs(&first).
		GetJSON("/api/conversations/"+formatID(conversation.ID)+"/messages?page=2").
		AssertOK().
		AssertJSONCount("data", 5)
}

func TestMessageRejectsEmptyContent(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	client.ActingAs(&first).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "   "}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.content", []any{"The content field is required."})
}

func TestOnlyConversationParticipantsCanSendOrReadMessages(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	outside := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	client.ActingAs(&outside).
		GetJSON("/api/conversations/" + formatID(conversation.ID) + "/messages").
		AssertStatus(http.StatusNotFound)

	client.ActingAs(&outside).
		PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "Forbidden"}).
		AssertStatus(http.StatusNotFound)
}

func TestMessageAPIsRejectUnauthenticatedRequests(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	client.GetJSON("/api/conversations/" + formatID(conversation.ID) + "/messages").AssertUnauthorized()
	client.PostJSON("/api/conversations/"+formatID(conversation.ID)+"/messages", map[string]any{"content": "Hello"}).AssertUnauthorized()
}

func createConversationForTest(t *testing.T, client *laraveltest.Client, first, second models.User) models.Conversation {
	conversation := models.Conversation{
		ParticipantOneID: first.ID,
		ParticipantTwoID: second.ID,
	}
	if err := model.Create(client.Context(), &conversation); err != nil {
		t.Fatal(err)
	}
	return conversation
}

func createMessageForTest(t *testing.T, client *laraveltest.Client, conversation models.Conversation, sender models.User, content string) models.Message {
	message := models.Message{
		ConversationID: conversation.ID,
		SenderID:       sender.ID,
		Content:        content,
	}
	if err := model.Create(client.Context(), &message); err != nil {
		t.Fatal(err)
	}
	return message
}
