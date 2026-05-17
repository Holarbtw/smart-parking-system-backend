package services

import (
	"context"
	"errors"
	"fmt"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
)

type AdminService struct {
	userRepo ports.UserRepository
	carRepo  ports.CarRepository
}

func NewAdminService(ur ports.UserRepository, cr ports.CarRepository) *AdminService {
	return &AdminService{
		userRepo: ur,
		carRepo:  cr,
	}
}

func (s *AdminService) GetUsersWithCarsByCenterID(ctx context.Context, centerID int) ([]domain.UserWithCars, error) {
	users, err := s.userRepo.GetUsersByCenterID(ctx, centerID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return []domain.UserWithCars{}, nil
		}
		return nil, fmt.Errorf("service.admin.GetUsersWithCarsByCenterID: %w", err)
	}

	ids := make([]int, len(users))

	for i, u := range users {
		ids[i] = u.ID
	}

	cars, err := s.carRepo.GetByUsersIDs(ctx, ids)
	if err != nil {
		if errors.Is(err, domain.ErrCarNotFound) {
			cars = []domain.Car{}
		} else {
			return nil, fmt.Errorf("service.admin.GetUsersWithCarsByCenterID: %w", err)
		}
	}

	carsMap := make(map[int][]domain.Car)
	for _, car := range cars {
		carsMap[car.UserID] = append(carsMap[car.UserID], car)
	}

	usersWithCars := make([]domain.UserWithCars, len(users))

	for i, u := range users {
		usersWithCars[i] = domain.UserWithCars{
			User: u,
			Cars: carsMap[u.ID],
		}
	}

	return usersWithCars, nil
}
