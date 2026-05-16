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

func (bcr *BusinessCenterRepository) GetAll(ctx context.Context) ([]domain.BusinessCenter, error) {
	query := `select id, name, address, timezone
					from business_centers`

	var rows []bcRow

	err := bcr.db.SelectContext(ctx, &rows, query)
	if err != nil {
		return nil, fmt.Errorf("repository.business_center.GetAll: %w", err)
	}

	businessCenters := make([]domain.BusinessCenter, len(rows))

	for i, row := range rows {
		businessCenters[i] = mapRowToBusinessCenter(row)
	}

	return businessCenters, nil
}
