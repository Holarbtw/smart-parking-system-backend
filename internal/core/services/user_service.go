package services

import (
	"context"
	"fmt"
	"net/mail"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
)

type UserService struct {
	userRepository ports.UserRepository
	carRepository  ports.CarRepository
	txManager      ports.TxManager
}

func NewUserService(UserRepository ports.UserRepository, CarRepository ports.CarRepository, txManager ports.TxManager) *UserService {
	return &UserService{
		userRepository: UserRepository,
		carRepository:  CarRepository,
		txManager:      txManager,
	}
}

func (us *UserService) GetMyProfile(ctx context.Context, userID int) (*domain.User, []domain.Car, error) {
	user, err := us.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("service.user.GetMyProfile: %w", err)
	}

	cars, err := us.carRepository.GetByUserID(ctx, userID)
	if err != nil {
		return user, []domain.Car{}, fmt.Errorf("service.user.GetMyProfile: %w", err)
	}

	return user, cars, nil
}

func (us *UserService) Update(ctx context.Context, newUser *domain.UserUpdateDTO) (*domain.User, error) {
	var updatedUser *domain.User
	err := us.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		user, err := us.userRepository.GetByIDForUpdate(ctx, newUser.ID)
		if err != nil {
			return err
		}

		if newUser.Email != nil {
			e, err := mail.ParseAddress(*newUser.Email)
			if err != nil {
				return domain.ErrInvalidEmailAddress
			}
			user.Email = e.Address
		}

		if newUser.HasRemote != nil {
			user.HasRemote = *newUser.HasRemote
		}

		if newUser.PhoneNumber != nil {
			normalized := NormalizePhone(*newUser.PhoneNumber)
			if !IsValidPhoneNumber(normalized) {
				return domain.ErrInvalidPhoneNumber
			}

			user.PhoneNumber = normalized
		}

		err = us.userRepository.Update(ctx, user)
		if err != nil {
			return err
		}

		updatedUser = user
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("service.user.Update: %w", err)
	}

	return updatedUser, nil
}
