package main

import (
	_ "context"
	"fmt"
	"net/http"
	"os"
	"smart-parking-system/internal/adapters/db/postgres"
	httpAdapter "smart-parking-system/internal/adapters/http"
	"smart-parking-system/internal/config"
	"smart-parking-system/internal/core/services"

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
	r := httpAdapter.NewRouter(h)

	http.ListenAndServe(":8080", r)

	// spots, err := service.GetSpots(context.Background())

	// for _, s := range spots {
	// 	fmt.Printf("ID: %d | №: %s | Status: %s | Floor: %d | EmployeeId: %v | CurrentHistoryId: %v | Expires at: %v\n",
	// 		s.Id, s.Number, s.Status, s.Floor, valOrNil(s.EmployeeId), valOrNil(s.CurrentHistoryId), s.ExpiresAt)
	// }
}

func valOrNil(p *int) interface{} {
	if p == nil {
		return nil
	}
	return *p
}
