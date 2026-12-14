package event

import (
	"github.com/go-chi/chi/v5"

	"github.com/yugo412/schedule-core/app"
	"github.com/yugo412/schedule-core/domains/event/handlers"
	"github.com/yugo412/schedule-core/domains/event/services"
	"github.com/yugo412/schedule-core/middleware"
)

func APIRoutes(app *app.App) func(chi.Router) {
	service := services.NewScheduleSearchService(
		app.Meilisearch,
		app.Config,
	)
	handler := handlers.NewScheduleHandler(app, service)

	return func(r chi.Router) {
		r.Use(middleware.CORS(app.Config.ApiCorsOrigins))
		r.Use(middleware.RateLimit(app.Config.ApiRateLimit))

		r.Get("/schedules", handler.List)
	}
}
