package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/cards"
	"app/handlers/catalogs"
	"app/handlers/gardens"
	"app/handlers/leaderboards"
	"app/handlers/profiles"
	"app/handlers/quizquestions"
	"app/handlers/registrations"
	"app/handlers/studyqueues"
	"app/handlers/studyreviews"
	"app/handlers/studysyncs"
	"app/handlers/topics"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/register", registrations.Store).
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("auth"))
	route.Post("/login", apitokens.Store).
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("auth"))

	route.Get("/topics", topics.Index)
	route.Get("/leaderboard", leaderboards.Index).
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("leaderboard"))
	route.Get("/catalog", catalogs.Index).
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("catalog"))

	authed := route.Middleware(auth.Via(apitokens.User))
	authed.Delete("/logout", apitokens.Destroy)
	authed.Get("/me", profiles.Show)
	authed.Patch("/me", profiles.Update)

	authed.Get("/garden", gardens.Show)
	authed.Get("/cards", cards.Index)
	authed.Get("/quiz/questions", quizquestions.Index)
	authed.Get("/study/queue", studyqueues.Show)
	authed.Post("/study/reviews", studyreviews.Store).
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("study-reviews"))
	authed.Post("/study/sync", studysyncs.Store).
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("study-sync"))
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"app":     "Vocabloom API",
		"laravel": laravel.Version,
	})
}
