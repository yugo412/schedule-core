package event

import (
	"github.com/go-chi/chi/v5"

	"github.com/yugo412/schedule-core/app"
	"github.com/yugo412/schedule-core/domains/event/handlers"
	"github.com/yugo412/schedule-core/domains/event/repositories"
	"github.com/yugo412/schedule-core/domains/event/services"
	"github.com/yugo412/schedule-core/middleware"
)

func APIRoutes(app *app.App) func(chi.Router) {
	searchService := services.NewScheduleSearchService(
		app.Meilisearch,
		app.Config,
	)
	repository := repositories.NewScheduleRepository(app.DB)
	detailService := services.NewScheduleDetailService(
		repository,
		app.Config,
	)
	handler := handlers.NewScheduleHandler(
		app,
		searchService,
		detailService,
	)

	return func(r chi.Router) {
		r.Use(middleware.CORS(app.Config.ApiCorsOrigins))
		r.Use(middleware.RateLimit(app.Config.ApiRateLimit))

		r.Get("/schedules", handler.List)
		r.Get("/schedules/{slug}", handler.Show)
	}
}
