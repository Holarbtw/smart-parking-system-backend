package services

import (
	"context"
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

func (ps *ParkingService) GetSpots(ctx context.Context) ([]domain.ParkingSpot, error) {
	data, err := ps.spotRepository.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (ps *ParkingService) GetSpot(ctx context.Context, id int) (*domain.ParkingSpot, error) {
	spot, err := ps.spotRepository.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	return spot, nil
}
