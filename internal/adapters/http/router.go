package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(handler *HttpHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID) // Каждому запросу добавляется айди

	r.Use(LoggingMiddleware)    // В консоль пишется каждый запрос
	r.Use(middleware.Recoverer) // Чтобы сервер не падал при панике

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Route("/spots", func(r chi.Router){
				r.Get("/", handler.GetSpots)
				r.Get("/{id}", handler.GetSpotById)
			})
		})
	})

	return r
}
