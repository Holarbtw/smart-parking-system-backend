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
	carH *CarHandler,
	adminH *AdminHandler,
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
				r.Get("/", parkingH.GetFloors)
				r.Get("/{floor}", parkingH.GetFloorPlan)
			})
		})
		r.Route("/reservations", func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/", reservationH.CreateReservation)
			r.Get("/me", reservationH.GetMyReservations)
			r.Route("/{id}", func(r chi.Router) {
				r.Patch("/", reservationH.PatchReservation)
				r.Route("/extend", func(r chi.Router) {
					r.Post("/", reservationH.Extend)
				})
			})

		})
		r.Route("/users", func(r chi.Router) {
			r.Use(authMiddleware)
			r.Route("/me", func(r chi.Router) {
				r.Patch("/", userH.Update)
				r.Get("/", userH.GetMe)
				r.Route("/cars", func(r chi.Router) {
					r.Post("/", carH.Create)
					r.Route("/{id}", func(r chi.Router) {
						r.Patch("/default", carH.SetDefault)
						r.Delete("/", carH.Delete)
						r.Patch("/", carH.Update)
					})
				})
			})
		})
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authH.Login)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(AdminMiddleware)
			r.Route("/business-centers", func(r chi.Router) {
				r.Get("/", adminH.GetAllBC)
				r.Route("/{bc_id}", func(r chi.Router) {
					r.Route("/users", func(r chi.Router) {
						r.Get("/", adminH.GetUsersByCenterID)
					})
					r.Get("/spots", adminH.GetSpots)
					r.Get("/spots/{id}", adminH.GetSpotById)
					r.Route("/floors", func(r chi.Router) {
						r.Get("/{floor}", adminH.GetFloorPlan)
					})
				})
			})
			r.Route("/users", func(r chi.Router) {
				r.Get("/", adminH.GetUsersByCenterID)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/reservations", adminH.GetUserReservations)
				})
			})
			r.Route("/spots", func(r chi.Router) {
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/reservations", adminH.GetSpotReservations)
				})
			})
			r.Route("/reservations", func(r chi.Router) {
				r.Post("/", adminH.CreateReservation)
			})
		})
	})

	return r
}
