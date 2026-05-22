package services

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"time"
)

const bookingFutureLimitDays = 3
const clockSkewGracePeriod = 1 * time.Minute
const minBookingTime = 1
const defaultParkingLimit = 12
const violationWindow = 30 * 24 * time.Hour

// Нужно добавить максимум для интервала брони и количество броней пользователя

const timeBeforeReservation = 5 // минуты
const extensionTime = 30        // минуты
const maxExtensionCount = 1

type ReservationService struct {
	txManager             ports.TxManager
	reservationRepository ports.ReservationRepository
	spotRepository        ports.SpotRepository
	userRepository        ports.UserRepository
	carRepository         ports.CarRepository
}

func NewReservationService(resRepo ports.ReservationRepository,
	spotRepo ports.SpotRepository,
	userRepo ports.UserRepository,
	carRepo ports.CarRepository,
	txManager ports.TxManager) *ReservationService {
	return &ReservationService{
		txManager:             txManager,
		reservationRepository: resRepo,
		spotRepository:        spotRepo,
		userRepository:        userRepo,
		carRepository:         carRepo,
	}
}

func (rs *ReservationService) CreateReservation(ctx context.Context, res domain.Reservation) (*domain.Reservation, error) {
	reservation := &domain.Reservation{
		SpotID: res.SpotID,
		UserID: res.UserID,
		CarID:  res.CarID,
		Status: res.Status,
		Type:   res.Type,
	}
	now := time.Now()

	cars, err := rs.carRepository.GetByUserID(ctx, res.UserID)
	ok := rs.checkCarOwnership(cars, res.CarID)
	if !ok {
		return nil, domain.ErrCarNotOwnedByUser
	}

	switch res.Type {
	case domain.ResTypeHold:
		reservation.PlannedStart = now
		reservation.PlannedEnd = now.Add(time.Hour)
		reservation.Status = "planned"
	case domain.ResTypeSchedule:
		if res.PlannedEnd.Sub(res.PlannedStart) <= 0 {
			return nil, domain.ErrInvalidResInterval
		}

		if res.PlannedEnd.Sub(res.PlannedStart) <= time.Hour*minBookingTime {
			return nil, domain.ErrIntervalTooSmall
		}
		if res.PlannedStart.Add(clockSkewGracePeriod).Before(now) {
			return nil, domain.ErrReservationInPast
		}
		if time.Until(res.PlannedStart) >= time.Hour*24*bookingFutureLimitDays {
			return nil, domain.ErrReservationTooFarInFuture
		}
		reservation.PlannedStart = res.PlannedStart
		reservation.PlannedEnd = res.PlannedEnd
		reservation.Status = "planned"
	case domain.ResTypeDriveIn:
		reservation.PlannedStart = now
		reservation.ActualStart = &now
		reservation.PlannedEnd = now.Add(time.Hour * defaultParkingLimit)
		reservation.Status = "active"
	default:
		return nil, domain.ErrInvalidResType
	}

	spot, err := rs.spotRepository.GetByID(ctx, res.SpotID)
	if err != nil {
		return nil, fmt.Errorf("service.reservation.CreateReservation: %w", err)
	}

	loc, err := time.LoadLocation(spot.Timezone)
	if err != nil {
		slog.Warn("Unable to load timezone, using UTC", "tz", spot.Timezone)
		loc = time.UTC
	}

	targetTime := reservation.PlannedStart.In(loc)

	dayStart := time.Date(targetTime.Year(), targetTime.Month(), targetTime.Day(), 0, 0, 0, 0, loc)

	dayEnd := dayStart.AddDate(0, 0, 1)

	dailyCount, err := rs.reservationRepository.CountDaily(ctx, res.UserID, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("service.reservation.CreateReservation: %w", err)
	}
	if dailyCount >= 3 {
		return nil, domain.ErrReservationLimitExceeded
	}

	userReservations, err := rs.reservationRepository.HasOverlapping(ctx, res.UserID, res.PlannedStart, res.PlannedEnd)

	if userReservations > 0 {
		return nil, domain.ErrUserHasOverlappingReservation
	}

	user, err := rs.userRepository.GetByID(ctx, res.UserID)
	if err != nil {
		return nil, fmt.Errorf("service.reservation.CreateReservation: %w", err)
	}
	if user.CenterID != spot.CenterID {
		return nil, domain.ErrUserFromDifferentCenter
	}

	if spot.RestrictionGroup != domain.CategoryNone && user.Category != spot.RestrictionGroup {
		return nil, domain.ErrNoAccessToSpot
	}

	id, err := rs.reservationRepository.Create(ctx, reservation)
	if err != nil {
		return nil, fmt.Errorf("service.reservation.CreateReservation: %w", err)
	}

	reservation.ID = id

	return reservation, nil
}

func (rs *ReservationService) GetByFilter(ctx context.Context, filter domain.ReservationFilter) ([]domain.ReservationInfo, error) {
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	if filter.Offset < 0 {
		filter.Offset = 0
	}

	res, err := rs.reservationRepository.GetByFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("service.reservation.GetByFilter: %w", err)
	}
	return res, nil
}

func (rs *ReservationService) Confirm(ctx context.Context, resID, userID int) (string, error) {
	var spotLabel string

	err := rs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		reservation, err := rs.reservationRepository.GetByIDForUpdate(ctx, resID)

		if err != nil {
			return fmt.Errorf("service.reservation.Confirm: %w", err)
		}

		spotLabel = reservation.SpotLabel

		if reservation.UserID != userID {
			slog.Warn("unauthorized check-in attempt",
				"reservation_id", resID,
				"request_user_id", userID,
				"actual_owner_id", reservation.UserID)
			return domain.ErrReservationOwnerMismatch
		}

		if reservation.Status != domain.ResStatusPlanned {
			return domain.ErrInvalidReservationStatus
		}

		now := time.Now().UTC()
		plannedStart := reservation.PlannedStart.UTC()
		plannedEnd := reservation.PlannedEnd.UTC()
		if now.After(plannedEnd) {
			return domain.ErrReservationExpired
		}

		if now.Before(plannedStart.Add(-time.Duration(timeBeforeReservation) * time.Minute)) {
			return domain.ErrCheckInTooEarly
		}

		occupied, err := rs.reservationRepository.IsSpotOccupied(ctx, reservation.SpotID)

		if err != nil {
			return fmt.Errorf("service.reservation.Confirm: %w", err)
		}

		if occupied {
			return domain.ErrSpotOccupied
		}

		return rs.reservationRepository.ConfirmReservation(ctx, resID, userID, &now)
	})

	return spotLabel, err
}

func (rs *ReservationService) CheckOut(ctx context.Context, resID, userID int) (string, error) {
	var spotLabel string

	err := rs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		reservation, err := rs.reservationRepository.GetByIDForUpdate(ctx, resID)

		if err != nil {
			return fmt.Errorf("service.reservation.CheckOut: %w", err)
		}

		spotLabel = reservation.SpotLabel

		if reservation.UserID != userID {
			slog.Warn("unauthorized check-out attempt",
				"reservation_id", resID,
				"request_user_id", userID,
				"actual_owner_id", reservation.UserID)
			return domain.ErrReservationOwnerMismatch
		}

		if reservation.Status != domain.ResStatusActive {
			return domain.ErrReservationNotStarted
		}

		now := time.Now().UTC()

		return rs.reservationRepository.CheckOut(ctx, resID, userID, &now)
	})

	return spotLabel, err
}

func (rs *ReservationService) checkCarOwnership(userCars []domain.Car, targetID int) bool {
	return slices.ContainsFunc(userCars, func(c domain.Car) bool {
		return c.ID == targetID
	})
}

func (rs *ReservationService) Cancel(ctx context.Context, resID, userID int) error {
	return rs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		reservation, err := rs.reservationRepository.GetByIDForUpdate(ctx, resID)

		if err != nil {
			return fmt.Errorf("service.reservation.Cancel: %w", err)
		}

		if reservation.UserID != userID {
			slog.Warn("unauthorized cancel attempt",
				"reservation_id", resID,
				"request_user_id", userID,
				"actual_owner_id", reservation.UserID)
			return domain.ErrReservationOwnerMismatch
		}

		if reservation.Status != domain.ResStatusPlanned {
			return domain.ErrInvalidResType
		}

		return rs.reservationRepository.Cancel(ctx, resID, userID)
	})
}

func (rs *ReservationService) Extend(ctx context.Context, resID, userID int) (*time.Time, error) {
	var newEndTime *time.Time
	err := rs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		reservation, err := rs.reservationRepository.GetByIDForUpdate(ctx, resID)

		if err != nil {
			return err
		}

		if reservation.UserID != userID {
			slog.Warn("unauthorized extend attempt",
				"reservation_id", resID,
				"request_user_id", userID,
				"actual_owner_id", reservation.UserID)
			return domain.ErrReservationOwnerMismatch
		}

		if reservation.Type != domain.ResTypeHold {
			return domain.ErrInvalidResType
		}

		if reservation.Status != domain.ResStatusPlanned {
			return domain.ErrInvalidReservationStatus
		}

		if reservation.ExtensionCount >= maxExtensionCount {
			return domain.ErrResExtensionLimitExceeded
		}

		reservation.PlannedEnd = reservation.PlannedEnd.Add(extensionTime * time.Minute)

		canExtend, err := rs.reservationRepository.CanExtend(ctx, &reservation.Reservation)

		if err != nil {
			return err
		}

		if !canExtend {
			return domain.ErrSpotAlreadyBooked
		}

		err = rs.reservationRepository.Extend(ctx, resID, reservation.PlannedEnd)

		if err != nil {
			return err
		}

		newEndTime = &reservation.PlannedEnd
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("service.reservation.Extend: %w", err)
	}

	return newEndTime, nil
}

func (rs *ReservationService) ProcessExpiredReservations(ctx context.Context) {
	now := time.Now()
	ids, err := rs.reservationRepository.GetExpiredIDs(ctx, now)
	if err != nil {
		slog.Error("Failed to get expired reservations", "err", err)
		return
	}

	for _, id := range ids {
		err := rs.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
			res, err := rs.reservationRepository.GetByIDForUpdate(ctx, id)
			if err != nil {
				return err
			}

			if res.Status != domain.ResStatusPlanned {
				return nil
			}

			err = rs.reservationRepository.SetNoShow(ctx, id)

			if err != nil {
				return err
			}

			since := now.Add(-violationWindow)
			_, err = rs.reservationRepository.CountRecentNoShows(ctx, res.UserID, since)
			if err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			slog.Error("Failed to process reservation no-show", "id", id, "err", err)
		}
	}
}
