package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(
	parkingH *ParkingHandler,
	userH *UserHandler,
	reservationH *ReservationHandler,
	authH *AuthHandler,
) http.Handler {
	r := chi.NewRouter()
	authMiddleware := NewAuthMiddleware(authH.authService)

	r.Use(middleware.RequestID) // Каждому запросу добавляется айди

	r.Use(LoggingMiddleware)    // В консоль пишется каждый запрос
	r.Use(middleware.Recoverer) // Чтобы сервер не падал при панике

	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/business-centers/{bc_id}", func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/spots", parkingH.GetSpots)
			r.Get("/spots/{id}", parkingH.GetSpotById)
			r.Route("/floors", func(r chi.Router) {
				r.Get("/{floor}", parkingH.GetFloorPlan)
			})
		})
		r.Route("/reservations", func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/", reservationH.CreateReservation)
			r.Get("/me", reservationH.GetMyReservations)
			r.Route("/{id}", func(r chi.Router) {
				r.Post("/check-out", reservationH.CheckOut)
				r.Post("/confirm", reservationH.Confirm)
			})
		})
		r.Route("/users", func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/me", userH.GetMe)
		})
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authH.Login)
		})
	})

	return r
}
