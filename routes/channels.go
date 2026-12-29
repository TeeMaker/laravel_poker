package routes

import (
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Presence("tables.{table}", table)
}

// Any signed-in user may watch a table, just as they may open its page.
func table(r *web.Request, user *models.User) (*broadcast.Member, error) {
	return &broadcast.Member{
		ID:   strconv.FormatInt(user.ID, 10),
		Info: map[string]any{"id": user.ID, "name": user.Name},
	}, nil
}
