package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"smart-parking-system/internal/domain"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type ParkingSpotDB struct {
	ID               int        `db:"spot_id"`
	Number           string     `db:"spot_number"`
	Status           string     `db:"status"`
	Floor            int        `db:"floor"`
	CenterId         int        `db:"center_id"`
	EmployeeId       *int       `db:"employee_id"`
	CurrentHistoryId *int       `db:"current_history_id"`
	ExpiresAt        *time.Time `db:"expires_at"`
}

type SpotRepository struct {
	db *sqlx.DB
}

func NewSpotRepository(db *sqlx.DB) *SpotRepository {
	return &SpotRepository{
		db: db,
	}
}

func (sp *SpotRepository) FindAll(ctx context.Context) ([]domain.ParkingSpot, error) {
	rows := []ParkingSpotDB{}

	requestId := middleware.GetReqID(ctx)

	query := `SELECT spot_id, spot_number, status, floor, center_id, 
	                 employee_id, current_history_id, expires_at 
	          		FROM parking_spots`
	err := sp.db.SelectContext(ctx, &rows, query)
	if err != nil {
		slog.Error("failed to fetch spots from db",
			"request_id", requestId,
			"err", err,
		)
		return nil, err
	}

	spots := make([]domain.ParkingSpot, len(rows))

	for i, r := range rows {
		spots[i] = domain.ParkingSpot{
			ID:               r.ID,
			Number:           r.Number,
			Status:           r.Status,
			Floor:            r.Floor,
			CenterId:         r.CenterId,
			EmployeeId:       r.EmployeeId,
			CurrentHistoryId: r.CurrentHistoryId,
			ExpiresAt:        r.ExpiresAt,
		}
	}

	return spots, nil
}

func (sp *SpotRepository) GetById(ctx context.Context, id int) (*domain.ParkingSpot, error) {
	row := ParkingSpotDB{}

	query := `SELECT spot_id, spot_number, status, floor, center_id, 
	                 employee_id, current_history_id, expires_at 
	          		FROM parking_spots
					WHERE spot_id = $1`
	err := sp.db.GetContext(ctx, &row, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrSpotNotFound
		}

		slog.Error("db error", "err", err, "id", id)
		return nil, err
	}

	spot := &domain.ParkingSpot{
		ID:               row.ID,
		Number:           row.Number,
		Status:           row.Status,
		Floor:            row.Floor,
		CenterId:         row.CenterId,
		EmployeeId:       row.EmployeeId,
		CurrentHistoryId: row.CurrentHistoryId,
		ExpiresAt:        row.ExpiresAt,
	}

	return spot, nil
}
