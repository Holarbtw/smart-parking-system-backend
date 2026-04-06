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
