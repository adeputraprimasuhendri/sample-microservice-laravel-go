package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/merchantprofiles"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/merchants", merchantprofiles.Index)
	route.Get("/merchants/{merchant_profile}", merchantprofiles.Show)
	route.Post("/merchants", merchantprofiles.Store)
	route.Patch("/merchants/{merchant_profile}", merchantprofiles.Update)
	route.Delete("/merchants/{merchant_profile}", merchantprofiles.Destroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
