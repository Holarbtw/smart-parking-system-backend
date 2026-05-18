package services

import (
	"context"
	"fmt"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
)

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
		return nil, fmt.Errorf("service.parking.GetSpots: %w", err)
	}
	return data, nil
}

func (ps *ParkingService) GetSpot(ctx context.Context, centerID, id int) (*domain.ParkingSpot, error) {
	spot, err := ps.spotRepository.GetSpotWithStatusByID(ctx, centerID, id)
	if err != nil {
		return nil, fmt.Errorf("service.parking.GetSpot: %w", err)
	}
	return spot, nil
}

func (ps *ParkingService) GetFloorPlan(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error) {
	plan, err := ps.spotRepository.GetFloorPlanMetadata(ctx, centerID, floorLevel)
	if err != nil {
		return nil, fmt.Errorf("service.parking.GetFloorPlan: %w", err)
	}

	spots, err := ps.spotRepository.GetSpotsByFloorID(ctx, plan.ID)

	if err != nil {
		return nil, fmt.Errorf("service.parking.GetFloorPlan: %w", err)
	}

	plan.Spots = spots

	return plan, nil
}
