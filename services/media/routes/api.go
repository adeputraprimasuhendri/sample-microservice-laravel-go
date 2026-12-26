package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/mediafiles"
	publicfiles "app/handlers/public/files"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/files", mediafiles.Index)
	route.Post("/files", mediafiles.Upload)
	route.Get("/files/{media_file}", mediafiles.Show)
	route.Delete("/files/{media_file}", mediafiles.Destroy)
	route.Get("/files/{media_file}/url", mediafiles.URL)

	// Public routes (no auth required)
	route.Prefix("/public").Group(func(route *routing.Router) {
		route.Get("/files", publicfiles.Index)
		route.Get("/files/{media_file}/content", publicfiles.Content)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
