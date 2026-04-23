package ports

import (
	"context"
	"smart-parking-system/internal/domain"
)

type ParkingService interface {
	GetSpots(ctx context.Context, centerID int) ([]domain.ParkingSpot, error)
	GetSpot(ctx context.Context, centerID, id int) (*domain.ParkingSpot, error)
	CreateReservation(ctx context.Context, res domain.Reservation) (int, error)
	GetFloorPlan(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error)
}
