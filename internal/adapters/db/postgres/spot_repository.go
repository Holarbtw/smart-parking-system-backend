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

type spotRow struct {
	ID               int    `db:"spot_id"`
	CenterID         int    `db:"center_id"`
	Label            string `db:"label"`
	Floor            int    `db:"floor"`
	RestrictionGroup string `db:"restriction_group"`

	ResStatus  *string    `db:"reservation_status"`
	PlannedEnd *time.Time `db:"planned_end"`

	UserID      *int    `db:"user_id"`
	FirstName   *string `db:"first_name"`
	LastName    *string `db:"last_name"`
	Email       *string `db:"email"`
	PhoneNumber *string `db:"phone_number"`
	Category    *string `db:"category"`
	HasRemote   *bool   `db:"has_remote"`

	CarID       *int    `db:"car_id"`
	PlateNumber *string `db:"plate_number"`
	BrandModel  *string `db:"brand_model"`
}

type SpotRepository struct {
	db *sqlx.DB
}

func NewSpotRepository(db *sqlx.DB) *SpotRepository {
	return &SpotRepository{
		db: db,
	}
}

func (sp *SpotRepository) GetSpotsWithStatus(ctx context.Context, centerID int) ([]domain.ParkingSpot, error) {
	query := `select 
	ps.id as "spot_id", 
	ps.center_id,
	ps.label,
	ps.floor,
	res.status as "reservation_status",
	res.planned_end,
	ps.restriction_group,
	u.id as "user_id",
	u.first_name, u.last_name, u.email, u.phone_number, u.category, u.has_remote,
	c.id as "car_id", c.plate_number, c.brand_model 
from parking_spots ps left join reservations res on 
	ps.id = res.spot_id and 
	(res.status = 'active' or 
	res.status = 'planned' and now() between res.planned_start and res.planned_end)
	left join users u on res.user_id = u.id left join cars c on res.car_id = c.id
where ps.center_id = $1`

	rows := []spotRow{}
	requestID := middleware.GetReqID(ctx)

	err := sp.db.SelectContext(ctx, &rows, query, centerID)
	if len(rows) == 0 {
		return nil, domain.ErrNoSpotsForBusinessCenter
	}
	if err != nil {
		slog.Error("failed to fetch spots from db",
			"request_id", requestID,
			"err", err,
		)
		return nil, err
	}

	spots := make([]domain.ParkingSpot, len(rows))
	for i, row := range rows {
		spot := mapRowToSpot(row)

		spots[i] = *spot
	}

	return spots, nil
}

func (sp *SpotRepository) GetSpotWithStatusByID(ctx context.Context, centerID, id int) (*domain.ParkingSpot, error) {
	row := spotRow{}

	query := `select 
	ps.id as "spot_id", 
	ps.center_id,
	ps.label,
	ps.floor,
	res.status as "reservation_status",
	res.planned_end,
	ps.restriction_group,
	u.id as "user_id",
	u.first_name, u.last_name, u.email, u.phone_number, u.category, u.has_remote,
	c.id as "car_id", c.plate_number, c.brand_model 
from parking_spots ps left join reservations res on 
	ps.id = res.spot_id and 
	(res.status = 'active' or 
	res.status = 'planned' and now() between res.planned_start and res.planned_end)
	left join users u on res.user_id = u.id left join cars c on res.car_id = c.id
where ps.center_id = $1 and ps.id = $2`
	err := sp.db.GetContext(ctx, &row, query, centerID, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrSpotNotFound
		}

		slog.Error("db error", "err", err, "id", id)
		return nil, err
	}

	spot := mapRowToSpot(row)

	return spot, nil
}

func (sp *SpotRepository) CreateReservation(ctx context.Context, res *domain.Reservation) (int, error) {
	query := `select count(*)
					from reservations
					where spot_id = $1 
						and status not in ('no_show', 'completed', 'cancelled') 
						and planned_start < $3
						and planned_end > $2`
	bookingCheckQuery := `select count(*) from reservations 
					where user_id = $1 
  						and status in ('planned', 'active')
  						and (planned_start < $3 and planned_end > $2)`
	locker := `select ps.restriction_group, ps.center_id from parking_spots ps where ps.id = $1 for update`
	userRow := `select u.center_id, u.category from users u where u.id = $1`

	tx, err := sp.db.BeginTxx(ctx, nil)
	defer tx.Rollback()
	if err != nil {
		slog.Error("error during transaction", "err", err.Error())
		return 0, err
	}

	// Блокируем выбранное парковочное место, чтобы с ним работал только один пользователь
	var spot struct {
		CenterID         int    `db:"center_id"`
		RestrictionGroup string `db:"restriction_group"`
	}
	err = tx.GetContext(ctx, &spot, locker, res.SpotID)
	slog.Info("Creating reservation", "spot_id", res.SpotID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrSpotNotFound
		}
		return 0, err
	}

	var user struct {
		CenterID int    `db:"center_id"`
		Category string `db:"category"`
	}
	err = tx.GetContext(ctx, &user, userRow, res.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrUserNotFound
		}
		return 0, err
	}

	if user.CenterID != spot.CenterID {
		return 0, domain.ErrUserFromDifferentCenter
	}

	if spot.RestrictionGroup != string(domain.CategoryNone) && user.Category != spot.RestrictionGroup {
		return 0, domain.ErrNoAccessToSpot
	}

	var count int
	err = tx.GetContext(ctx, &count, query, res.SpotID, res.PlannedStart, res.PlannedEnd)
	if err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, domain.ErrSpotIsAlreadyBooked
	}

	var bookings int
	err = tx.GetContext(ctx, &bookings, bookingCheckQuery, res.UserID, res.PlannedStart, res.PlannedEnd)
	if err != nil {
		return 0, err
	}
	if bookings > 0 {
		return 0, domain.ErrUserHasOverlappingReservation
	}

	bookingQuery := `insert into reservations (user_id, spot_id, car_id, status, res_type, planned_start, planned_end) 
							values($1, $2, $3, 'planned', $4, $5, $6) returning id`

	var id int
	err = tx.QueryRowContext(ctx, bookingQuery, res.UserID, res.SpotID, res.CarID, res.Type, res.PlannedStart, res.PlannedEnd).Scan(&id)
	if err != nil {
		slog.Error("insertion in DB error", "err", err)
		return 0, err
	}
	return id, tx.Commit()
}

func mapRowToSpot(row spotRow) *domain.ParkingSpot {
	spot := &domain.ParkingSpot{
		ID:               row.ID,
		CenterID:         row.CenterID,
		Label:            row.Label,
		Floor:            row.Floor,
		RestrictionGroup: domain.Category(row.RestrictionGroup),
	}

	if row.UserID != nil {
		spot.OccupiedBy = &domain.User{
			ID:          *row.UserID,
			FirstName:   *row.FirstName,
			LastName:    *row.LastName,
			Email:       *row.Email,
			PhoneNumber: *row.PhoneNumber,
			Category:    domain.Category(*row.Category),
			HasRemote:   *row.HasRemote,
		}

		if *row.ResStatus == "active" {
			spot.Status = domain.SpotStatusOccupied
		} else {
			spot.Status = domain.SpotStatusBooked
		}
	} else {
		spot.Status = domain.SpotStatusFree
	}

	if row.CarID != nil {
		spot.OccupiedByCar = &domain.Car{
			ID:          *row.CarID,
			PlateNumber: *row.PlateNumber,
			BrandModel:  *row.BrandModel,
		}
	}

	if row.PlannedEnd != nil {
		spot.CurrentReservation = &domain.Reservation{
			PlannedEnd: *row.PlannedEnd,
		}
	}
	return spot
}
