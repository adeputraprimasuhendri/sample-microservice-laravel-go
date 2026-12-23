package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/categories"
	"app/handlers/docs"
	"app/handlers/productprices"
	"app/handlers/products"
	"app/handlers/productspecs"
	publiccategories "app/handlers/public/categories"
	publicproducts "app/handlers/public/products"
	"app/handlers/spectypes"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/docs", docs.UI)
	route.Get("/docs/openapi.yaml", docs.Spec)

	route.Post("/categories", categories.Store)
	route.Get("/categories/tree/tree", categories.Tree)
	route.Get("/categories/{category}", categories.Show)
	route.Get("/categories/{category}/ancestors", categories.Ancestors)
	route.Patch("/categories/{category}", categories.Update)
	route.Delete("/categories/{category}", categories.Destroy)

	route.Get("/products", products.Index)
	route.Post("/products", products.Store)
	route.Get("/products/{product}", products.Show)
	route.Patch("/products/{product}", products.Update)
	route.Delete("/products/{product}", products.Destroy)

	route.Get("/products/{product}/prices", productprices.Index)
	route.Post("/products/{product}/prices", productprices.Store)
	route.Patch("/products/{product}/prices/{price}", productprices.Update)
	route.Delete("/products/{product}/prices/{price}", productprices.Destroy)

	route.Get("/products/{product}/specs", productspecs.Index)
	route.Post("/products/{product}/specs", productspecs.Store)
	route.Patch("/products/{product}/specs/{spec}", productspecs.Update)
	route.Delete("/products/{product}/specs/{spec}", productspecs.Destroy)

	route.Get("/spec-types", spectypes.Index)
	route.Post("/spec-types", spectypes.Store)
	route.Patch("/spec-types/{spec_type}", spectypes.Update)
	route.Delete("/spec-types/{spec_type}", spectypes.Destroy)

	// Public API (read-only, no auth required)
	route.Prefix("/public").Group(func(route *routing.Router) {
		route.Get("/products", publicproducts.Index)
		route.Get("/products/{product}", publicproducts.Show)

		route.Get("/categories/tree", publiccategories.Tree)
		route.Get("/categories/{category}", publiccategories.Show)
		route.Get("/categories/{category}/ancestors", publiccategories.Ancestors)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
