package services

import (
	"context"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"time"
)

const bookingFutureLimitDays = 3
const clockSkewGracePeriod = 1 * time.Minute
const minBookingTime = 1
const defaultParkingLimit = 12

// Нужно добавить максимум для интервала брони и количество броней пользователя

type ParkingService struct {
	spotRepository ports.SpotRepository
}

func NewParkingService(SpotRepository ports.SpotRepository) *ParkingService {
	return &ParkingService{
		spotRepository: SpotRepository,
	}
}

func (ps *ParkingService) GetSpots(ctx context.Context, centerID int) ([]domain.ParkingSpot, error) {
	data, err := ps.spotRepository.GetSpotsWithStatus(ctx, centerID)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (ps *ParkingService) GetSpot(ctx context.Context, centerID, id int) (*domain.ParkingSpot, error) {
	spot, err := ps.spotRepository.GetSpotWithStatusByID(ctx, centerID, id)
	if err != nil {
		return nil, err
	}
	return spot, nil
}

func (ps *ParkingService) GetFloorPlan(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error) {
	plan, err := ps.spotRepository.GetFloorPlan(ctx, centerID, floorLevel)
	if err != nil {
		return nil, err
	}
	return plan, nil
}
