package postgres

import (
	"context"
	"fmt"
	"smart-parking-system/internal/domain"

	"github.com/jmoiron/sqlx"
)

type BusinessCenterRepository struct {
	db *sqlx.DB
}

func NewBusinessCenterRepository(db *sqlx.DB) *BusinessCenterRepository {
	return &BusinessCenterRepository{
		db: db,
	}
}

type bcRow struct {
	ID       int    `db:"id"`
	Name     string `db:"name"`
	Address  string `db:"address"`
	TimeZone string `db:"timezone"`
}

func (repository *BusinessCenterRepository) GetAll(ctx context.Context) ([]domain.BusinessCenter, error) {
	query := `select id, name, address, timezone
					from business_centers`

	var rows []bcRow

	err := repository.db.SelectContext(ctx, &rows, query)
	if err != nil {
		return nil, fmt.Errorf("repository.business_center.GetAll: %w", err)
	}

	businessCenters := make([]domain.BusinessCenter, len(rows))

	for i, row := range rows {
		businessCenters[i] = mapRowToBusinessCenter(row)
	}

	return businessCenters, nil
}

func (repository *BusinessCenterRepository) GetFloors(ctx context.Context, ID int) ([]int, error) {
	query := `select level
					from floors
					where center_id = $1`
	var floors []int
	err := repository.db.SelectContext(ctx, &floors, query, ID)

	if err != nil {
		return nil, fmt.Errorf("repository.business_center.GetFloors: %w", err)
	}

	if len(floors) == 0 {
		return nil, domain.ErrBusinessCenterNotFound
	}

	return floors, nil
}
