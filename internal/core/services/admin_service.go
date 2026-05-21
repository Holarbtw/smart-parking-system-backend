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
	resRepo  ports.ReservationRepository
	spotRepo ports.SpotRepository
}

func NewAdminService(ur ports.UserRepository, cr ports.CarRepository, rr ports.ReservationRepository, sr ports.SpotRepository) *AdminService {
	return &AdminService{
		userRepo: ur,
		carRepo:  cr,
		resRepo:  rr,
		spotRepo: sr,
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

func (s *AdminService) GetUserReservations(ctx context.Context, filter domain.ReservationFilter) ([]domain.ReservationInfo, error) {
	_, err := s.userRepo.GetByID(ctx, *filter.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("service.admin.GetUserReservations: %w", err)
	}

	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	if filter.Offset < 0 {
		filter.Offset = 0
	}

	res, err := s.resRepo.GetByFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("service.admin.GetUserReservations: %w", err)
	}
	return res, nil
}

func (s *AdminService) GetSpotReservations(ctx context.Context, filter domain.ReservationFilter) ([]domain.ReservationInfo, error) {
	_, err := s.spotRepo.GetByID(ctx, *filter.SpotID)
	if err != nil {
		if errors.Is(err, domain.ErrSpotNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("service.admin.GetSpotReservations: %w", err)
	}

	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	if filter.Offset < 0 {
		filter.Offset = 0
	}

	res, err := s.resRepo.GetByFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("service.admin.GetSpotReservations: %w", err)
	}
	return res, nil
}
