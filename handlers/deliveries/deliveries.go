package deliveries

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	current := models.CurrentUser(r)

	deliveredCount, err := actions.MarkAllConversationsAsDelivered(r, current.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"delivered_count": deliveredCount,
	})
}
