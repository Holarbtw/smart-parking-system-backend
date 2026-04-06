package ports

import (
	"context"
	"smart-parking-system/internal/domain"
)

type SpotRepository interface {
	FindAll(ctx context.Context) ([]domain.ParkingSpot, error)
}
