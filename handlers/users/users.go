package users

import (
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SearchFilters struct {
	Q string `json:"q"`
}

type UserResponse struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Email      string     `json:"email"`
	IsOnline   bool       `json:"is_online"`
	LastSeenAt *time.Time `json:"last_seen_at"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[SearchFilters]()
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	query := model.Query[models.User]().WhereNe("id", current.ID)
	if queryText := strings.TrimSpace(filters.Q); queryText != "" {
		search := "%" + queryText + "%"
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.Where("name", "like", search).OrWhere("email", "like", search)
		})
	}

	users, err := query.OrderBy("name").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	userIDs := make([]int64, len(users))
	for i := range users {
		userIDs[i] = users[i].ID
	}

	presences, err := actions.PresenceStatesForUsers(r, userIDs)
	if err != nil {
		return web.Fail(err)
	}

	response := make([]UserResponse, 0, len(users))
	for i := range users {
		state := presences[users[i].ID]
		response = append(response, UserResponse{
			ID:         users[i].ID,
			Name:       users[i].Name,
			Email:      users[i].Email,
			IsOnline:   state.IsOnline,
			LastSeenAt: state.LastSeenAt,
		})
	}

	return web.JSON(response)
}
