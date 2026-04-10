package ports

import (
	"context"
	"smart-parking-system/internal/domain"
)

type ParkingService interface {
	GetSpots(ctx context.Context) ([]domain.ParkingSpot, error)
	GetSpot(ctx context.Context, id int) (*domain.ParkingSpot, error)
}
