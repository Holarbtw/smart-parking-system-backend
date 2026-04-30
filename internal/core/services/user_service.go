package services

import (
	"context"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
)

type UserService struct {
	userRepository ports.UserRepository
	carRepository  ports.CarRepository
}

func NewUserService(UserRepository ports.UserRepository, CarRepository ports.CarRepository) *UserService {
	return &UserService{
		userRepository: UserRepository,
		carRepository:  CarRepository,
	}
}

func (us *UserService) GetMyProfile(ctx context.Context, userID int) (*domain.User, []domain.Car, error) {
	user, err := us.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	cars, err := us.carRepository.GetByUserID(ctx, userID)
	if err != nil {
		return user, []domain.Car{}, err
	}

	return user, cars, nil
}
