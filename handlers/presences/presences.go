package presences

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type PresenceSession struct {
	ClientID string `json:"client_id"`
}

func (f *PresenceSession) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClientID, rule.Required, rule.Max(128)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PresenceSession]()
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if err := actions.TouchPresence(r, current.ID, strings.TrimSpace(form.ClientID)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"is_online": true,
	})
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[PresenceSession]()
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if err := actions.LeavePresence(r, current.ID, strings.TrimSpace(form.ClientID)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"is_online": false,
	})
}
