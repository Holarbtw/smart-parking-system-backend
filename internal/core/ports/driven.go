package ports

import (
	"context"
	"smart-parking-system/internal/domain"
	"time"
)

type SpotRepository interface {
	GetSpotsWithStatus(ctx context.Context, centerID int) ([]domain.ParkingSpot, error)
	GetSpotWithStatusByID(ctx context.Context, centerID, spotID int) (*domain.ParkingSpot, error)
	CreateReservation(ctx context.Context, res *domain.Reservation) (int, error)
	GetFloorPlan(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error)

	CountDailyReservations(ctx context.Context, userID int, start, end time.Time) (int, error)
	UserHasOverlappingReservations(ctx context.Context, userID int, start, end time.Time) (int, error)
	GetUserData(ctx context.Context, userID int) (*domain.User, error)
	GetSpotData(ctx context.Context, spotID int) (*domain.ParkingSpot, error)
}
