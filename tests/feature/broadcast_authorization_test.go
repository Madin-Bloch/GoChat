package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestConversationParticipantsCanAuthorizePrivateChannel(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "chatgo-test",
		"REVERB_APP_KEY":       "chatgo-test-key",
		"REVERB_APP_SECRET":    "chatgo-test-secret",
	}))
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	body := map[string]any{
		"socket_id":    "1234.5678",
		"channel_name": "private-conversations." + formatID(conversation.ID),
	}

	client.ActingAs(&first).PostJSON("/broadcasting/auth", body).AssertStatus(http.StatusOK)
	client.ActingAs(&second).PostJSON("/broadcasting/auth", body).AssertStatus(http.StatusOK)
}

func TestOutsiderCannotAuthorizePrivateConversationChannel(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "chatgo-test",
		"REVERB_APP_KEY":       "chatgo-test-key",
		"REVERB_APP_SECRET":    "chatgo-test-secret",
	}))
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	outside := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	client.ActingAs(&outside).
		PostJSON("/broadcasting/auth", map[string]any{
			"socket_id":    "1234.5678",
			"channel_name": "private-conversations." + formatID(conversation.ID),
		}).
		AssertForbidden()
}

func TestGuestCannotAuthorizePrivateConversationChannel(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "chatgo-test",
		"REVERB_APP_KEY":       "chatgo-test-key",
		"REVERB_APP_SECRET":    "chatgo-test-secret",
	}))
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	conversation := createConversationForTest(t, client, first, second)

	client.PostJSON("/broadcasting/auth", map[string]any{
		"socket_id":    "1234.5678",
		"channel_name": "private-conversations." + formatID(conversation.ID),
	}).AssertForbidden()
}

func TestUserChannelAuthorizationAllowsOnlyMatchingUser(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "chatgo-test",
		"REVERB_APP_KEY":       "chatgo-test-key",
		"REVERB_APP_SECRET":    "chatgo-test-secret",
	}))
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	body := map[string]any{
		"socket_id":    "1234.5678",
		"channel_name": "private-users." + formatID(user.ID),
	}

	client.ActingAs(&user).PostJSON("/broadcasting/auth", body).AssertStatus(http.StatusOK)
	client.ActingAs(&other).PostJSON("/broadcasting/auth", body).AssertForbidden()
	client.PostJSON("/broadcasting/auth", body).AssertForbidden()
}

func TestOnlinePresenceChannelAllowsAuthenticatedUsersAndRejectsGuests(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "chatgo-test",
		"REVERB_APP_KEY":       "chatgo-test-key",
		"REVERB_APP_SECRET":    "chatgo-test-secret",
	}))
	user := client.Create(factories.User)

	body := map[string]any{
		"socket_id":    "1234.5678",
		"channel_name": "presence-online",
	}

	client.ActingAs(&user).
		PostJSON("/broadcasting/auth", body).
		AssertStatus(http.StatusOK)

	client.PostJSON("/broadcasting/auth", body).AssertForbidden()
}
