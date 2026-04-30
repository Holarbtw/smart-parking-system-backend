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
    ps.restriction_group,
    res.status as "reservation_status",
    res.planned_end,
    u.id as "user_id",
    u.first_name, u.last_name, u.email, u.phone_number, u.category, u.has_remote,
    c.id as "car_id", c.plate_number, c.brand, c.model, c.color
from parking_spots ps 
join floors f on ps.floor_id = f.id 
left join lateral (
    select r.status, r.planned_end, r.user_id, r.car_id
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
left join cars c on res.car_id = c.id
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
					from parking_spots ps 
					join floors f on ps.floor_id = f.id 
					left join lateral (
						select r.status, r.planned_end, r.user_id, r.car_id
						from reservations r
						where r.spot_id = ps.id 
						and r.status in ('active', 'planned')
						and now() < r.planned_end
						order by 
							case when r.status = 'active' then 1 else 2 end, 
							r.planned_start asc
						limit 1
					) res on true
					left join users u on res.user_id = u.id 
					left join cars c on res.car_id = c.id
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
	spotsQuery := `
						select 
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
						from parking_spots ps 
						join floors f on ps.floor_id = f.id 
						left join lateral (
							select r.status, r.planned_end, r.user_id, r.car_id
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
						left join cars c on res.car_id = c.id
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
