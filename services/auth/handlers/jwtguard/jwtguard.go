package jwtguard

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	userID, err := services.From(r).JWT.Parse(token)
	if err != nil {
		return nil, nil
	}

	user, err := model.Query[models.User]().Find(r, userID)

	return auth.Found(&user, err)
}
