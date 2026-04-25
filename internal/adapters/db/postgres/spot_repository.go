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
	X                int    `db:"x"`
	Y                int    `db:"y"`
	W                int    `db:"w"`
	H                int    `db:"h"`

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
	Brand       *string `db:"brand"`
	Model       *string `db:"model"`
	Color       *string `db:"color"`
}

type floorRow struct {
	ID            int    `db:"id"`
	SvgBackground string `db:"svg_background"`
	ViewBox       string `db:"viewbox"`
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
	f.center_id as "center_id",
	ps.label,
	f.level as "floor",
	ps.x, ps.y, ps.w, ps.h,
	res.status as "reservation_status",
	res.planned_end,
	ps.restriction_group,
	u.id as "user_id",
	u.first_name, u.last_name, u.email, u.phone_number, u.category, u.has_remote,
	c.id as "car_id", c.plate_number, c.brand, c.model, c.color 
from parking_spots ps join floors f on ps.floor_id = f.id 
	left join reservations res on 
	ps.id = res.spot_id and 
	(res.status = 'active' or 
	res.status = 'planned' and now() between res.planned_start and res.planned_end)
	left join users u on res.user_id = u.id left join cars c on res.car_id = c.id
where f.center_id = $1`

	rows := []spotRow{}
	requestID := middleware.GetReqID(ctx)

	err := sp.db.SelectContext(ctx, &rows, query, centerID)

	if err != nil {
		slog.Error("failed to fetch spots from db",
			"request_id", requestID,
			"err", err,
		)
		return nil, err
	} else {
		if len(rows) == 0 {
			return nil, domain.ErrNoSpotsForBusinessCenter
		}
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
	f.center_id as "center_id",
	ps.label,
	f.level as "floor",
	ps.x, ps.y, ps.w, ps.h,
	res.status as "reservation_status",
	res.planned_end,
	ps.restriction_group,
	u.id as "user_id",
	u.first_name, u.last_name, u.email, u.phone_number, u.category, u.has_remote,
	c.id as "car_id", c.plate_number, c.brand, c.model, c.color
	from parking_spots ps join floors f on ps.floor_id = f.id 
	left join reservations res on 
	ps.id = res.spot_id and 
	(res.status = 'active' or 
	res.status = 'planned' and now() between res.planned_start and res.planned_end)
	left join users u on res.user_id = u.id left join cars c on res.car_id = c.id
	where f.center_id = $1 and ps.id = $2`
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
	locker := `select ps.restriction_group, f.center_id from parking_spots ps join floors f on ps.floor_id = f.id where ps.id = $1 for update`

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

	var count int
	err = tx.GetContext(ctx, &count, query, res.SpotID, res.PlannedStart, res.PlannedEnd)
	if err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, domain.ErrSpotIsAlreadyBooked
	}

	bookingQuery := `insert into reservations (
            user_id, spot_id, car_id, status, res_type, 
            planned_start, planned_end, actual_start
        ) 
		values($1, $2, $3, $4, $5, $6, $7, $8) returning id`

	var id int
	err = tx.QueryRowContext(ctx, bookingQuery,
		res.UserID,
		res.SpotID,
		res.CarID,
		res.Status,
		res.Type,
		res.PlannedStart,
		res.PlannedEnd,
		res.ActualStart).Scan(&id)
	if err != nil {
		slog.Error("insertion in DB error", "err", err)
		return 0, err
	}
	return id, tx.Commit()
}

func (sp *SpotRepository) CountDailyReservations(ctx context.Context, userID int, start, end time.Time) (int, error) {
	dailyLimitQuery := `select count(*)
								from reservations r 
								where r.user_id = $1
									and r.planned_start >= $2
									and r.planned_start < $3
									and r.status != 'cancelled'
									AND r.res_type IN ('schedule', 'hold')`
	var dailyBookings int
	err := sp.db.GetContext(ctx, &dailyBookings, dailyLimitQuery, userID, start, end)
	if err != nil {
		return 0, err
	}
	return dailyBookings, nil
}

func (sp *SpotRepository) UserHasOverlappingReservations(ctx context.Context, userID int, start, end time.Time) (int, error) {
	overlappingQuery := `select count(*) from reservations 
				where user_id = $1 
					and status in ('planned', 'active')
					and (planned_start < $3 and planned_end > $2)`
	var userReservations int
	err := sp.db.GetContext(ctx, &userReservations, overlappingQuery, userID, start, end)
	if err != nil {
		return 0, err
	}
	return userReservations, nil
}

func (sp *SpotRepository) GetUserData(ctx context.Context, userID int) (*domain.User, error) {
	userRow := `select u.center_id, u.category from users u where u.id = $1`
	var user struct {
		CenterID int    `db:"center_id"`
		Category string `db:"category"`
	}

	err := sp.db.GetContext(ctx, &user, userRow, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}

	userData := &domain.User{
		ID:       userID,
		CenterID: user.CenterID,
		Category: domain.Category(user.Category),
	}

	return userData, nil
}

func (sp *SpotRepository) GetSpotData(ctx context.Context, spotID int) (*domain.ParkingSpot, error) {
	spotQuery := `
        select ps.restriction_group, f.center_id, bc.timezone 
        from parking_spots ps 
        join floors f ON ps.floor_id = f.id 
        join business_centers bc on f.center_id = bc.id
        where ps.id = $1`

	var spot struct {
		CenterID         int    `db:"center_id"`
		RestrictionGroup string `db:"restriction_group"`
		Timezone         string `db:"timezone"`
	}
	err := sp.db.GetContext(ctx, &spot, spotQuery, spotID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrSpotNotFound
		}
		return nil, err
	}

	parkingSpot := &domain.ParkingSpot{
		ID:               spotID,
		CenterID:         spot.CenterID,
		RestrictionGroup: domain.Category(spot.RestrictionGroup),
		Timezone:         spot.Timezone,
	}
	return parkingSpot, nil
}

func (sp *SpotRepository) GetFloorPlan(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error) {
	floorQuery := `select
							f.id,
							f.svg_background,
							f.viewbox 
						from floors f
						where f.center_id = $1 and f.level = $2`
	spotsQuery := `select 
							ps.id as "spot_id", 
							f.center_id as "center_id",
							ps.label,
							f.level as "floor",
							ps.x, ps.y, ps.w, ps.h,
							res.status as "reservation_status",
							res.planned_end,
							ps.restriction_group,
							u.id as "user_id",
							u.first_name, u.last_name, u.email, u.phone_number, u.category, u.has_remote,
							c.id as "car_id", c.plate_number, c.brand, c.model, c.color
						from parking_spots ps join floors f on ps.floor_id = f.id 
							left join reservations res on 
							ps.id = res.spot_id and 
							(res.status = 'active' or 
							res.status = 'planned' and now() between res.planned_start and res.planned_end)
							left join users u on res.user_id = u.id left join cars c on res.car_id = c.id
						where f.id = $1`
	floor := floorRow{}
	requestID := middleware.GetReqID(ctx)

	err := sp.db.GetContext(ctx, &floor, floorQuery, centerID, floorLevel)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrFloorNotFound
		}

		slog.Error("db error", "err", err)
		return nil, err
	}

	rows := []spotRow{}
	err = sp.db.SelectContext(ctx, &rows, spotsQuery, floor.ID)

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

	floorPlan := domain.FloorPlan{
		SvgBackground: floor.SvgBackground,
		ViewBox:       floor.ViewBox,
		Spots:         spots,
	}

	return &floorPlan, nil
}

func mapRowToSpot(row spotRow) *domain.ParkingSpot {
	spot := &domain.ParkingSpot{
		ID:               row.ID,
		CenterID:         row.CenterID,
		Label:            row.Label,
		Floor:            row.Floor,
		RestrictionGroup: domain.Category(row.RestrictionGroup),
		X:                row.X,
		Y:                row.Y,
		W:                row.W,
		H:                row.H,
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
			Brand:       *row.Brand,
			Model:       *row.Model,
			Color:       *row.Color,
		}
	}

	if row.PlannedEnd != nil {
		spot.CurrentReservation = &domain.Reservation{
			PlannedEnd: *row.PlannedEnd,
		}
	}
	return spot
}
