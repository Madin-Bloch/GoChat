package feature_test

import (
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAuthenticatedUserCanListOwnConversations(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	outside := client.Create(factories.User)

	own := models.Conversation{ParticipantOneID: first.ID, ParticipantTwoID: second.ID}
	if err := model.Create(client.Context(), &own); err != nil {
		t.Fatal(err)
	}

	other := models.Conversation{ParticipantOneID: outside.ID, ParticipantTwoID: second.ID}
	if err := model.Create(client.Context(), &other); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first).
		GetJSON("/api/conversations").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.id", own.ID)
}

func TestAuthenticatedUserCanStartPrivateConversation(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)

	client.ActingAs(&first).
		PostJSON("/api/conversations", map[string]any{"user_id": second.ID}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("participant_one.id", first.ID).
		AssertJSONPath("participant_two.id", second.ID)

	client.AssertDatabaseCount("conversations", 1)
}

func TestStartingExistingConversationReturnsExistingConversation(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)

	conversation := models.Conversation{ParticipantOneID: first.ID, ParticipantTwoID: second.ID}
	if err := model.Create(client.Context(), &conversation); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first).
		PostJSON("/api/conversations", map[string]any{"user_id": second.ID}).
		AssertOK().
		AssertJSONPath("id", conversation.ID)

	client.AssertDatabaseCount("conversations", 1)
}

func TestStartingConversationWithSelfReturnsValidationError(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)

	client.ActingAs(&first).
		PostJSON("/api/conversations", map[string]any{"user_id": first.ID}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.user_id", []any{"You cannot start a conversation with yourself."})
}

func TestUserCanShowOwnConversation(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)

	conversation := models.Conversation{ParticipantOneID: first.ID, ParticipantTwoID: second.ID}
	if err := model.Create(client.Context(), &conversation); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&second).
		GetJSON("/api/conversations/"+formatID(conversation.ID)).
		AssertOK().
		AssertJSONPath("id", conversation.ID)
}

func TestNonParticipantCannotShowConversation(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	outside := client.Create(factories.User)

	conversation := models.Conversation{ParticipantOneID: first.ID, ParticipantTwoID: second.ID}
	if err := model.Create(client.Context(), &conversation); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&outside).
		GetJSON("/api/conversations/" + formatID(conversation.ID)).
		AssertStatus(http.StatusNotFound)
}

func TestConversationAPIsRejectUnauthenticatedRequests(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/conversations").AssertUnauthorized()
	client.PostJSON("/api/conversations", map[string]any{"user_id": 999999}).AssertUnauthorized()
}

func formatID(id int64) string {
	return fmt.Sprintf("%d", id)
}
