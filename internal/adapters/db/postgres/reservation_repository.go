package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"log/slog"
	"smart-parking-system/internal/domain"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type resInfoRow struct {
	ID             int                      `db:"id"`
	SpotID         int                      `db:"spot_id"`
	SpotLabel      string                   `db:"label"`
	UserID         int                      `db:"user_id"`
	CarID          int                      `db:"car_id"`
	Status         domain.ReservationStatus `db:"status"`
	Type           domain.ReservationType   `db:"res_type"`
	PlannedStart   time.Time                `db:"planned_start"`
	PlannedEnd     time.Time                `db:"planned_end"`
	ActualStart    *time.Time               `db:"actual_start"`
	ActualEnd      *time.Time               `db:"actual_end"`
	CreatedAt      time.Time                `db:"created_at"`
	ExtensionCount int                      `db:"extension_count"`
}

type resRow struct {
	ID             int                      `db:"id"`
	SpotID         int                      `db:"spot_id"`
	UserID         int                      `db:"user_id"`
	CarID          int                      `db:"car_id"`
	Status         domain.ReservationStatus `db:"status"`
	Type           domain.ReservationType   `db:"res_type"`
	PlannedStart   time.Time                `db:"planned_start"`
	PlannedEnd     time.Time                `db:"planned_end"`
	ActualStart    *time.Time               `db:"actual_start"`
	ActualEnd      *time.Time               `db:"actual_end"`
	ExtensionCount int                      `db:"extension_count"`
}

type ReservationRepository struct {
	db *sqlx.DB
}

func NewReservationRepository(db *sqlx.DB) *ReservationRepository {
	return &ReservationRepository{
		db: db,
	}
}

func (sp *ReservationRepository) Create(ctx context.Context, res *domain.Reservation) (int, error) {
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
		return 0, fmt.Errorf("repository.reservation.Create: %w", err)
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
		return 0, fmt.Errorf("repository.reservation.Create: %w", err)
	}

	var count int
	err = tx.GetContext(ctx, &count, query, res.SpotID, res.PlannedStart, res.PlannedEnd)
	if err != nil {
		return 0, fmt.Errorf("repository.reservation.Create: %w", err)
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
		return 0, fmt.Errorf("repository.reservation.Create: %w", err)
	}
	return id, tx.Commit()
}

func (rr *ReservationRepository) CountDaily(ctx context.Context, userID int, start, end time.Time) (int, error) {
	dailyLimitQuery := `select count(*)
								from reservations r 
								where r.user_id = $1
									and r.planned_start >= $2
									and r.planned_start < $3
									and r.status != 'cancelled'
									AND r.res_type IN ('schedule', 'hold')`
	var dailyBookings int
	err := rr.db.GetContext(ctx, &dailyBookings, dailyLimitQuery, userID, start, end)
	if err != nil {
		return 0, fmt.Errorf("repository.reservation.CountDaily: %w", err)
	}
	return dailyBookings, nil
}

func (rr *ReservationRepository) HasOverlapping(ctx context.Context, userID int, start, end time.Time) (int, error) {
	overlappingQuery := `select count(*) from reservations 
				where user_id = $1 
					and status in ('planned', 'active')
					and (planned_start < $3 and planned_end > $2)`
	var userReservations int
	err := rr.db.GetContext(ctx, &userReservations, overlappingQuery, userID, start, end)
	if err != nil {
		return 0, fmt.Errorf("repository.reservation.HasOverlapping: %w", err)
	}
	return userReservations, nil
}

func (rr *ReservationRepository) GetByFilter(ctx context.Context, filter domain.ReservationFilter) ([]domain.ReservationInfo, error) {
	args := []any{}
	query := `select
						r.id,
						r.spot_id,
						ps.label,
						r.user_id,
						r.car_id,
						r.status,
						r.res_type,
						r.planned_start,
						r.planned_end,
						r.actual_start,
						r.actual_end,
						r.created_at
					from reservations r join parking_spots ps on r.spot_id = ps.id 
					where 1=1`

	if filter.UserID != nil {
		query += ` and r.user_id = ?`
		args = append(args, *filter.UserID)
	}

	if filter.SpotID != nil {
		query += ` and r.spot_id = ?`
		args = append(args, *filter.SpotID)
	}

	if len(filter.Statuses) != 0 {
		query += ` and r.status in (?)`
		args = append(args, filter.Statuses)
	}

	query, args, err := sqlx.In(query, args...)
	if err != nil {
		return nil, fmt.Errorf("repository.reservation.GetByFilter: %w", err)
	}

	query += " order by created_at desc limit ? offset ?"
	args = append(args, filter.Limit, filter.Offset)

	query = rr.db.Rebind(query)

	var rows []resInfoRow
	err = rr.db.SelectContext(ctx, &rows, query, args...)
	if err != nil {
		return nil, fmt.Errorf("repository.reservation.GetByFilter: %w", err)
	}

	res := make([]domain.ReservationInfo, len(rows))
	for i, row := range rows {
		res[i] = mapRowToReservationInfo(row)
	}
	return res, nil
}

func (rr *ReservationRepository) GetByIDForUpdate(ctx context.Context, ID int) (*domain.ReservationInfo, error) {
	query := `select
						r.id,
						r.user_id,
						r.spot_id,
						ps.label,
						r.car_id,
						r.status,
						r.res_type,
						r.planned_start,
						r.planned_end,
						r.actual_start,
						r.actual_end,
						r.extension_count
					from reservations r join parking_spots ps on r.spot_id = ps.id
					where r.id = $1 for update of r`
	var row resInfoRow

	var executor sqlx.QueryerContext = rr.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}

	err := sqlx.GetContext(ctx, executor, &row, query, ID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrReservationNotFound
		}
		return nil, fmt.Errorf("repository.reservation.GetByID: %w", err)
	}

	res := mapRowToReservationInfo(row)

	return &res, nil
}

func (rr *ReservationRepository) ConfirmReservation(ctx context.Context, resID, userID int, start *time.Time) error {
	query := `update reservations
					set status = 'active',
						actual_start = $2
					where id = $1 and status = 'planned' and user_id = $3`

	var exec sqlx.ExtContext = rr.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}

	result, err := exec.ExecContext(ctx, query, resID, start, userID)

	if err != nil {
		return fmt.Errorf("repository.reservation.ConfirmReservation: %w", err)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("repository.reservation.ConfirmReservation: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrStateConflict
	}

	return nil
}

func (rr *ReservationRepository) IsSpotOccupied(ctx context.Context, ID int) (bool, error) {
	query := `select count(*) 
					from reservations 
					where spot_id = $1 
					and status = 'active' 
					and now() < planned_end`

	var executor sqlx.QueryerContext = rr.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}

	var count int

	err := sqlx.GetContext(ctx, executor, &count, query, ID)

	if err != nil {
		return false, fmt.Errorf("repository.reservation.IsSpotOccupied: %w", err)
	}

	return count > 0, nil
}

func (rr *ReservationRepository) CheckOut(ctx context.Context, resID, userID int, end *time.Time) error {
	query := `update reservations
					set status = 'completed',
						actual_end = $2
					where id = $1 and status = 'active' and user_id = $3`

	var exec sqlx.ExtContext = rr.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}

	result, err := exec.ExecContext(ctx, query, resID, end, userID)
	if err != nil {
		return fmt.Errorf("repository.reservation.CheckOut: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository.reservation.CheckOut: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrStateConflict
	}

	return nil
}

func (rr *ReservationRepository) Cancel(ctx context.Context, resID, userID int) error {
	query := `update reservations
					set status = 'cancelled'
					where id = $1 and status = 'planned' and user_id = $2`

	var exec sqlx.ExtContext = rr.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}

	result, err := exec.ExecContext(ctx, query, resID, userID)
	if err != nil {
		return fmt.Errorf("repository.reservation.Cancel: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository.reservation.Cancel: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrStateConflict
	}

	return nil
}

func (rr *ReservationRepository) HasActiveReservations(ctx context.Context, carID int) (bool, error) {
	query := `select exists(
					select 1
					from reservations r
					where r.car_id = $1
					and r.status in ('active', 'planned')
				)`
	var executor sqlx.QueryerContext = rr.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}

	var hasActive bool
	err := sqlx.GetContext(ctx, executor, &hasActive, query, carID)

	if err != nil {
		return false, fmt.Errorf("repository.reservation.HasActiveReservations: %w", err)
	}

	return hasActive, nil
}

func (rr *ReservationRepository) CanExtend(ctx context.Context, res *domain.Reservation) (bool, error) {
	query := `select r.id
					from reservations r
					where r.spot_id = $1 
						and r.id != $2
						and r.status in ('planned', 'active')
						and r.planned_start < $4
						and r.planned_end > $3
					limit 1;`
	var executor sqlx.QueryerContext = rr.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}
	var id int
	err := sqlx.GetContext(ctx, executor, &id, query,
		res.SpotID,
		res.ID,
		res.PlannedStart,
		res.PlannedEnd,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return true, nil
		}
		return false, fmt.Errorf("repository.reservation.CanExtend check: %w", err)
	}

	return false, nil
}

func (rr *ReservationRepository) Extend(ctx context.Context, ID int, newEndTime time.Time) error {
	query := `update reservations
					set extension_count = extension_count + 1,
						planned_end = $2
					where id = $1`

	var exec sqlx.ExtContext = rr.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}

	result, err := exec.ExecContext(ctx, query, ID, newEndTime)
	if err != nil {
		return fmt.Errorf("repository.reservation.Extend: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository.reservation.Extend: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrReservationNotFound
	}

	return nil
}

func (rr *ReservationRepository) GetExpiredIDs(ctx context.Context, now time.Time) ([]int, error) {
	query := `select id from reservations 
              where status = 'planned' 
              and res_type in ('hold', 'schedule') 
              and planned_end < $1`

	var executor sqlx.QueryerContext = rr.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}

	var ids []int
	err := sqlx.SelectContext(ctx, executor, &ids, query, now)
	if err != nil {
		return nil, fmt.Errorf("repository.reservation.GetExpiredIDs: %w", err)
	}

	return ids, nil
}

func (rr *ReservationRepository) CountRecentNoShows(ctx context.Context, userID int, sinceTime time.Time) (int, error) {
	query := `select count(*) from reservations 
					where user_id = $1 
					and status = 'no_show' 
					and planned_start >= $2;`

	var executor sqlx.QueryerContext = rr.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}

	var count int

	err := sqlx.GetContext(ctx, executor, &count, query, userID, sinceTime)
	if err != nil {
		return 0, fmt.Errorf("repository.reservation.CountRecentNoShows: %w", err)
	}

	return count, nil
}

func (rr *ReservationRepository) SetNoShow(ctx context.Context, ID int) error {
	query := `update reservations
					set status = 'no_show'
					where id = $1`

	var exec sqlx.ExtContext = rr.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}

	result, err := exec.ExecContext(ctx, query, ID)

	if err != nil {
		return fmt.Errorf("repository.reservation.SetNoShow: %w", err)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("repository.reservation.SetNoShow: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrReservationNotFound
	}

	return nil
}
