package main

import (
	_ "context"
	"fmt"
	"net/http"
	"os"
	"smart-parking-system/internal/adapters/db/postgres"
	httpAdapter "smart-parking-system/internal/adapters/http"
	"smart-parking-system/internal/core/services"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("../.env")
	if err != nil {
		fmt.Printf("Failed to load godotenv: %v\n", err)
		os.Exit(1)
	}
	db_user := os.Getenv("DB_USER")
	db_password := os.Getenv("DB_PASSWORD")
	db_name := os.Getenv("DB_NAME")
	dsn := fmt.Sprintf("postgres://%s:%s@localhost:5430/%s?sslmode=disable", db_user, db_password, db_name)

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
