package ports

import (
	"context"
	"smart-parking-system/internal/domain"
)

type SpotRepository interface {
	GetSpotsWithStatus(ctx context.Context, centerID int) ([]domain.ParkingSpot, error)
	GetSpotWithStatusByID(ctx context.Context, centerID, spotID int) (*domain.ParkingSpot, error)
	CreateReservation(ctx context.Context, res *domain.Reservation) (int, error)
	GetFloorPlan(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error)
}
