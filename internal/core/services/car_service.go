package services

import (
	"context"
	"fmt"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
)

type CarService struct {
	txManager ports.TxManager
	userRepo  ports.UserRepository
	carRepo   ports.CarRepository
}

func NewCarService(txManager ports.TxManager, userRepo ports.UserRepository, carRepo ports.CarRepository) *CarService {
	return &CarService{
		txManager: txManager,
		userRepo:  userRepo,
		carRepo:   carRepo,
	}
}

func (cs *CarService) Create(ctx context.Context, car domain.Car) (int, error) {
	var newCarID int
	err := cs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		id, err := cs.carRepo.Create(ctx, car)
		if err != nil {
			return err
		}
		newCarID = id

		user, err := cs.userRepo.GetByID(ctx, car.UserID)
		if err != nil {
			return err
		}

		if user.DefaultCarID == nil {
			err := cs.userRepo.SetDefaultCar(ctx, user.ID, newCarID)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("service.car.Create: %w", err)
	}
	return newCarID, nil
}
