package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"smart-parking-system/internal/adapters/db/postgres"
	httpAdapter "smart-parking-system/internal/adapters/http"
	"smart-parking-system/internal/config"
	"smart-parking-system/internal/core/services"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func main() {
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
		fmt.Printf("Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()
	fmt.Println("Connected successfully with sqlx and pgx!")

	repository := postgres.NewSpotRepository(db)
	service := services.NewParkingService(repository)
	h := httpAdapter.NewHttpHandler(service)
	router := httpAdapter.NewRouter(h)

	srv := &http.Server{
		Addr: ":8080",
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Printf("Starting server on %s...\n", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Printf("Server forced to shutdown: %v\n", err)
		}
	}()

	<- ctx.Done()

	fmt.Println("\nShutdown signal received. Cleaning up...")

	shutDownContext, close := context.WithTimeout(context.Background(), 5*time.Second)
	defer close()

	if err := srv.Shutdown(shutDownContext); err != nil{
		fmt.Printf("Server Shutdown Failed: %+v", err)
	}

	fmt.Println("Server exited gracefully")
}