package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/articles"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Resource("articles", routing.Resource{
		Index:   articles.Index,
		Create:  articles.Create,
		Store:   articles.Store,
		Show:    articles.Show,
		Edit:    articles.Edit,
		Update:  articles.Update,
		Destroy: articles.Destroy,
	})

	route.Get("/articles/all", articles.All)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
