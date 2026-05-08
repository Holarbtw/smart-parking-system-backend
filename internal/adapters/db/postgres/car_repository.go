package postgres

import (
	"context"
	"fmt"

	"smart-parking-system/internal/domain"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type carRow struct {
	ID          int    `db:"id"`
	PlateNumber string `db:"plate_number"`
	Brand       string `db:"brand"`
	Model       string `db:"model"`
	Color       string `db:"color"`
}

type CarRepository struct {
	db *sqlx.DB
}

func NewCarRepository(db *sqlx.DB) *CarRepository {
	return &CarRepository{
		db: db,
	}
}

func (cr *CarRepository) GetByUserID(ctx context.Context, userID int) ([]domain.Car, error) {
	query := `select 
						c.id,
						c.plate_number,
						c.brand,
						c.model,
						c.color
					from cars c
					where c.user_id = $1`
	var carsRow []carRow

	err := cr.db.SelectContext(ctx, &carsRow, query, userID)
	if err != nil {
		return nil, fmt.Errorf("repository.car.GetByUserID: %w", err)
	}

	cars := make([]domain.Car, len(carsRow))

	for i, row := range carsRow {
		cars[i] = mapRowToCar(row)
	}

	return cars, nil
}
