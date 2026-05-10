package services

import (
	"context"
	"fmt"
	"log/slog"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
)

type CarService struct {
	txManager ports.TxManager
	userRepo  ports.UserRepository
	carRepo   ports.CarRepository
	resRepo   ports.ReservationRepository
}

func NewCarService(txManager ports.TxManager, userRepo ports.UserRepository, carRepo ports.CarRepository, reservationRepo ports.ReservationRepository) *CarService {
	return &CarService{
		txManager: txManager,
		userRepo:  userRepo,
		carRepo:   carRepo,
		resRepo:   reservationRepo,
	}
}

func (cs *CarService) Create(ctx context.Context, car domain.Car) (int, error) {
	var newCarID int
	err := cs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		car.PlateNumber = NormalizePlateNumber(car.PlateNumber)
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
			err := cs.userRepo.SetDefaultCar(ctx, user.ID, &newCarID)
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

func (cs *CarService) MakeDefault(ctx context.Context, carID, userID int) error {
	err := cs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		car, err := cs.carRepo.GetByID(ctx, carID)
		if err != nil {
			return err
		}

		if car.UserID != userID {
			slog.Warn("unauthorized set default car attempt",
				"car_id", carID,
				"request_user_id", userID,
				"actual_owner_id", car.UserID)
			return domain.ErrCarNotFound
		}

		err = cs.userRepo.SetDefaultCar(ctx, userID, &carID)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("service.car.MakeDefault: %w", err)
	}
	return nil
}

func (cs *CarService) Delete(ctx context.Context, carID, userID int) error {
	err := cs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		car, err := cs.carRepo.GetByID(ctx, carID)
		if err != nil {
			return err
		}

		if car.UserID != userID {
			slog.Warn("unauthorized delete car attempt",
				"car_id", carID,
				"request_user_id", userID,
				"actual_owner_id", car.UserID)
			return domain.ErrCarNotFound
		}

		hasActive, err := cs.resRepo.HasActiveReservations(ctx, carID)

		if err != nil {
			return err
		}

		if hasActive {
			return domain.ErrCarHasActiveReservations
		}

		err = cs.carRepo.SoftDelete(ctx, carID, userID)
		if err != nil {
			return err
		}

		user, err := cs.userRepo.GetByID(ctx, userID)
		if err != nil {
			return err
		}

		if user.DefaultCarID != nil && *user.DefaultCarID == carID {
			err = cs.userRepo.SetDefaultCar(ctx, userID, nil)

			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("service.car.Delete: %w", err)
	}
	return nil
}

func (cs *CarService) Update(ctx context.Context, newCar *domain.CarUpdateDTO) (*domain.Car, error) {
	var newCarData *domain.Car
	err := cs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		car, err := cs.carRepo.GetByIDForUpdate(ctx, newCar.ID)
		if err != nil {
			return err
		}

		if car.UserID != newCar.UserID {
			slog.Warn("unauthorized update car attempt",
				"car_id", car.ID,
				"request_user_id", newCar.UserID,
				"actual_owner_id", car.UserID)
			return domain.ErrCarNotFound
		}

		if newCar.PlateNumber != nil {
			car.PlateNumber = NormalizePlateNumber(*newCar.PlateNumber)
		}

		if newCar.Brand != nil {
			car.Brand = *newCar.Brand
		}

		if newCar.Model != nil {
			car.Model = *newCar.Model
		}

		if newCar.Color != nil {
			car.Color = *newCar.Color
		}

		err = cs.carRepo.Update(ctx, car)
		if err != nil {
			return err
		}

		newCarData = car

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("service.car.Update: %w", err)
	}

	return newCarData, nil
}
