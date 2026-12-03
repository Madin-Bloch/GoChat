package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestConversationAndMessageModels(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)

	conversation := models.Conversation{
		ParticipantOneID: second.ID,
		ParticipantTwoID: first.ID,
	}
	if err := model.Create(client.Context(), &conversation); err != nil {
		t.Fatal(err)
	}
	if conversation.ParticipantOneID != first.ID || conversation.ParticipantTwoID != second.ID {
		t.Errorf("participants were not normalized: got (%d, %d)", conversation.ParticipantOneID, conversation.ParticipantTwoID)
	}

	message := models.Message{
		ConversationID: conversation.ID,
		SenderID:       second.ID,
		Content:        "Hello",
	}
	if err := model.Create(client.Context(), &message); err != nil {
		t.Fatal(err)
	}

	loaded, err := model.Query[models.Conversation]().
		With("participant_one", "participant_two", "messages", "messages.sender").
		Find(client.Context(), conversation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ParticipantOne == nil || loaded.ParticipantTwo == nil {
		t.Fatal("expected both conversation participants to load")
	}
	if len(loaded.Messages) != 1 || loaded.Messages[0].Sender == nil {
		t.Fatal("expected the message and its sender to load")
	}
}

func TestMessageRejectsSenderOutsideConversation(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	outside := client.Create(factories.User)

	conversation := models.Conversation{
		ParticipantOneID: first.ID,
		ParticipantTwoID: second.ID,
	}
	if err := model.Create(client.Context(), &conversation); err != nil {
		t.Fatal(err)
	}

	message := models.Message{
		ConversationID: conversation.ID,
		SenderID:       outside.ID,
		Content:        "Not allowed",
	}
	if err := model.Create(client.Context(), &message); err == nil {
		t.Fatal("expected an outside sender to be rejected")
	}
}
