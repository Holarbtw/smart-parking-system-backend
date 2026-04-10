package postgres

import (
	"context"
	"log/slog"
	"smart-parking-system/internal/domain"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type ParkingSpotDB struct {
	Id               int        `db:"spot_id"`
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
			Id:               r.Id,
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
