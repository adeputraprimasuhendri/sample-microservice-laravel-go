package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apilogin"
	"app/handlers/apiprofile"
	"app/handlers/apiregister"
	"app/handlers/jwtguard"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/register", apiregister.Store)
	route.Post("/login", apilogin.Store)

	route.Middleware(auth.Via(jwtguard.User)).Group(func(route *routing.Router) {
		route.Get("/profile", apiprofile.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
