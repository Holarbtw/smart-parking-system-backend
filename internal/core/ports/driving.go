package ports

import (
	"context"
	"smart-parking-system/internal/domain"
)

type ParkingService interface {
	GetSpots(ctx context.Context) ([]domain.ParkingSpot, error)
}
