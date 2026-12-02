package routes

import (
	"app/handlers/posts"
	"app/uploads"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

var formLimits = web.Limits{Body: 2 << 20, Uploads: 6 << 20, Files: 1}

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", func(*web.Request) *web.Response { return web.Redirect("/posts") })
	route.Get("/set-locale/{locale}", posts.SwitchLocale)
	route.Get("/storage/posts/{name}", uploads.Serve)
	route.Patch("/posts/{post}/feature", posts.Feature)
	route.Limits(formLimits).Resource("posts", routing.Resource{
		Index: posts.Index, Create: posts.Create, Store: posts.Store,
		Show: posts.Show, Edit: posts.Edit, Update: posts.Update, Destroy: posts.Destroy,
	})
}

func API(route *routing.Router, _ *config.Config) {
	route.Name("api.").Middleware(auth.Via(posts.TokenUser)).Limits(formLimits).Resource("posts", routing.Resource{
		Index: posts.APIIndex, Store: posts.APIStore, Show: posts.APIShow,
		Update: posts.APIUpdate, Destroy: posts.APIDestroy,
	})
}
