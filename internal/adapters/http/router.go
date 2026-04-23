package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(handler *HttpHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID) // Каждому запросу добавляется айди

	r.Use(LoggingMiddleware)    // В консоль пишется каждый запрос
	r.Use(middleware.Recoverer) // Чтобы сервер не падал при панике

	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/business-centers/{bc_id}", func(r chi.Router) {
			r.Get("/spots", handler.GetSpots)
			r.Get("/spots/{id}", handler.GetSpotById)
			r.Route("/floors", func(r chi.Router) {
				r.Get("/{floor}", handler.GetFloorPlan)
			})
		})
		r.Route("/reservations", func(r chi.Router) {
			r.Post("/", handler.CreateReservation)
		})
	})

	return r
}
