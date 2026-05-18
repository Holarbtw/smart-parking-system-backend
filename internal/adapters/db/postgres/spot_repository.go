package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"smart-parking-system/internal/domain"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

const baseSpotQuery = `select 
						ps.id as "spot_id", 
						f.center_id,
						ps.label,
						f.level as "floor",
						ps.x, ps.y, ps.w, ps.h,
						res.reservation_id,                  
						res.status as "reservation_status",
						res.planned_start,                   
						res.planned_end,
						res.actual_start,                    
						ps.restriction_group,
						u.id as "user_id",
						u.first_name, u.last_name, u.email, u.phone_number, u.category, u.has_remote,
						c.id as "car_id", c.plate_number, c.brand, c.model, c.color
					from parking_spots ps 
					join floors f on ps.floor_id = f.id 
					left join lateral (
						select r.id as reservation_id, r.status, r.planned_start, r.planned_end, r.actual_start, r.user_id, r.car_id
						from reservations r
						where r.spot_id = ps.id 
						and r.status in ('active', 'planned')
						and now() < r.planned_end
						and (
							r.status = 'active'
							or 
							now() >= r.planned_start
						)
						order by 
							case when r.status = 'active' then 1 else 2 end, 
							r.planned_start asc
						limit 1
					) res on true
					left join users u on res.user_id = u.id 
					left join cars c on res.car_id = c.id`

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

	ResID        *int       `db:"reservation_id"`
	ResStatus    *string    `db:"reservation_status"`
	PlannedStart *time.Time `db:"planned_start"`
	PlannedEnd   *time.Time `db:"planned_end"`
	ActualStart  *time.Time `db:"actual_start"`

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
	query := baseSpotQuery + ` where f.center_id = $1`

	rows := []spotRow{}

	err := sp.db.SelectContext(ctx, &rows, query, centerID)

	if err != nil {
		return nil, fmt.Errorf("repository.spot.GetSpotsWithStatus: %w", err)
	}

	if len(rows) == 0 {
		return nil, domain.ErrNoSpotsForBusinessCenter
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

	query := baseSpotQuery + ` where f.center_id = $1 and ps.id = $2`

	err := sp.db.GetContext(ctx, &row, query, centerID, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrSpotNotFound
		}

		return nil, fmt.Errorf("repository.spot.GetSpotWithStatusByID: %w", err)
	}

	spot := mapRowToSpot(row)

	return spot, nil
}

func (sp *SpotRepository) GetByID(ctx context.Context, spotID int) (*domain.ParkingSpot, error) {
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
		return nil, fmt.Errorf("repository.spot.GetByID: %w", err)
	}

	parkingSpot := &domain.ParkingSpot{
		ID:               spotID,
		CenterID:         spot.CenterID,
		RestrictionGroup: domain.Category(spot.RestrictionGroup),
		Timezone:         spot.Timezone,
	}
	return parkingSpot, nil
}

func (sp *SpotRepository) GetFloorPlanMetadata(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error) {
	query := `select id, svg_background, viewbox from floors where center_id = $1 and level = $2`

	var row floorRow
	err := sp.db.GetContext(ctx, &row, query, centerID, floorLevel)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrFloorNotFound
		}
		return nil, fmt.Errorf("repository.spot.GetFloorPlanMetadata: %w", err)
	}

	floor := &domain.FloorPlan{
		ID:            row.ID,
		SvgBackground: row.SvgBackground,
		ViewBox:       row.ViewBox,
	}

	return floor, nil
}

func (sp *SpotRepository) GetSpotsByFloorID(ctx context.Context, floorID int) ([]domain.ParkingSpot, error) {
	query := baseSpotQuery + ` where f.id = $1`

	rows := []spotRow{}
	err := sp.db.SelectContext(ctx, &rows, query, floorID)
	if err != nil {
		return nil, fmt.Errorf("repository.spot.GetSpotsByFloorID: %w", err)
	}

	spots := make([]domain.ParkingSpot, len(rows))
	for i, row := range rows {
		spot := mapRowToSpot(row)

		spots[i] = *spot
	}

	return spots, nil
}
