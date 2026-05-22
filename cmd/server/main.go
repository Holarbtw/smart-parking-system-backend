package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"smart-parking-system/internal/adapters/db/postgres"
	httpHandlers "smart-parking-system/internal/adapters/http"
	"smart-parking-system/internal/config"
	"smart-parking-system/internal/core/services"
	"smart-parking-system/internal/workers"
	"sync"
	"syscall"
	"time"

	_ "smart-parking-system/docs"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

const tokenTTL = 8 * time.Hour

// @title Smart parking system API
// @version 1.0
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description Type "Bearer " followed by a space and then your token.
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg := config.GetConfig()

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DB.User,
		cfg.DB.Password,
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Name,
	)

	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		slog.Error("Unable to connect to database",
			"err", err)
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("Connected to db")

	spotRepo := postgres.NewSpotRepository(db)
	userRepo := postgres.NewUserRepository(db)
	carRepo := postgres.NewCarRepository(db)
	resRepo := postgres.NewReservationRepository(db)
	txManger := postgres.NewTransactionManager(db)
	bcRepo := postgres.NewBusinessCenterRepository(db)
	adminLogsRepo := postgres.NewAdminLogsRepository(db)

	userService := services.NewUserService(userRepo, carRepo, txManger)
	parkingService := services.NewParkingService(spotRepo)
	reservationService := services.NewReservationService(resRepo, spotRepo, userRepo, carRepo, txManger)
	carService := services.NewCarService(txManger, userRepo, carRepo, resRepo)
	authService := services.NewAuthService(userRepo, cfg.JWTSecret, tokenTTL)
	bcService := services.NewBusinessCenterService(bcRepo)
	adminService := services.NewAdminService(userRepo, carRepo, resRepo, spotRepo)
	adminLogsService := services.NewAdminLogsService(adminLogsRepo)

	reservationWorker := workers.NewReservationWorker(reservationService)

	parkingHandler := httpHandlers.NewParkingHandler(parkingService, bcService)
	userHandler := httpHandlers.NewUserHandler(userService)
	reservationHandler := httpHandlers.NewReservationHandler(reservationService)
	authHandler := httpHandlers.NewAuthHandler(authService)
	carHandler := httpHandlers.NewCarHandler(carService)
	adminHandler := httpHandlers.NewAdminHandler(bcService, adminService, parkingService, reservationService, adminLogsService)

	router := httpHandlers.NewRouter(parkingHandler, userHandler, reservationHandler, authHandler, carHandler, adminHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()
		reservationWorker.Run(ctx)
	}()

	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server forced to shutdown",
				"err", err)
		}
	}()

	<-ctx.Done()

	shutDownContext, close := context.WithTimeout(context.Background(), 5*time.Second)
	defer close()

	if err := srv.Shutdown(shutDownContext); err != nil {
		slog.Error("Server Shutdown Failed",
			"err", err)
	}

	slog.Info("Waiting for background worker to finish...")
	wg.Wait()
	slog.Info("All background processes finished. Exiting.")
}
