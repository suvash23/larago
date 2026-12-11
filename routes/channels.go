package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("tasks.{id}", func(r *web.Request, user *models.User) (bool, error) {
		id, err := r.PathInt("id")
		if err != nil {
			return false, nil
		}
		return user.ID == id, nil
	})
}
