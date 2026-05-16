package services

import (
	"context"
	"fmt"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
)

type BusinessCenterService struct {
	bcRepo ports.BusinessCenterRepository
}

func NewBusinessCenterService(bcRepo ports.BusinessCenterRepository) *BusinessCenterService {
	return &BusinessCenterService{
		bcRepo: bcRepo,
	}
}

func (service *BusinessCenterService) GetAll(ctx context.Context) ([]domain.BusinessCenter, error) {
	businessCenters, err := service.bcRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.business_center.GetAll: %w", err)
	}

	return businessCenters, nil
}

func (service *BusinessCenterService) GetFloors(ctx context.Context, ID int) ([]int, error) {
	floors, err := service.bcRepo.GetFloors(ctx, ID)
	if err != nil {
		return nil, fmt.Errorf("service.business_center.GetFloors: %w", err)
	}

	return floors, nil
}
