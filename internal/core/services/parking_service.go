package services

import (
	"context"
	"log/slog"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"time"
)

const bookingFutureLimitDays = 3
const clockSkewGracePeriod = 1 * time.Minute
const minBookingTime = 1
const defaultParkingLimit = 12

// Нужно добавить максимум для интервала брони и количество броней пользователя

type ParkingService struct {
	spotRepository ports.SpotRepository
}

func NewParkingService(SpotRepository ports.SpotRepository) *ParkingService {
	return &ParkingService{
		spotRepository: SpotRepository,
	}
}

func (ps *ParkingService) GetSpots(ctx context.Context, centerID int) ([]domain.ParkingSpot, error) {
	data, err := ps.spotRepository.GetSpotsWithStatus(ctx, centerID)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (ps *ParkingService) GetSpot(ctx context.Context, centerID, id int) (*domain.ParkingSpot, error) {
	spot, err := ps.spotRepository.GetSpotWithStatusByID(ctx, centerID, id)
	if err != nil {
		return nil, err
	}
	return spot, nil
}

func (ps *ParkingService) CreateReservation(ctx context.Context, res domain.Reservation) (int, error) {
	reservation := &domain.Reservation{
		SpotID: res.SpotID,
		UserID: res.UserID,
		CarID:  res.CarID,
		Status: res.Status,
		Type:   res.Type,
	}
	now := time.Now()

	switch res.Type {
	case domain.ResTypeHold:
		reservation.PlannedStart = now
		reservation.PlannedEnd = now.Add(time.Hour)
		reservation.Status = "planned"
	case domain.ResTypeSchedule:
		if res.PlannedEnd.Sub(res.PlannedStart) <= 0 {
			return 0, domain.ErrInvalidResInterval
		}

		if res.PlannedEnd.Sub(res.PlannedStart) <= time.Hour*minBookingTime {
			return 0, domain.ErrIntervalTooSmall
		}
		if res.PlannedStart.Add(clockSkewGracePeriod).Before(now) {
			return 0, domain.ErrReservationInPast
		}
		if time.Until(res.PlannedStart) >= time.Hour*24*bookingFutureLimitDays {
			return 0, domain.ErrReservationTooFarInFuture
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
		return 0, domain.ErrInvalidResType
	}

	spot, err := ps.spotRepository.GetSpotData(ctx, res.SpotID)
	if err != nil {
		return 0, err
	}

	loc, err := time.LoadLocation(spot.Timezone)
	if err != nil {
		slog.Warn("Unable to load timezone, using UTC", "tz", spot.Timezone)
		loc = time.UTC
	}

	targetTime := reservation.PlannedStart.In(loc)

	dayStart := time.Date(targetTime.Year(), targetTime.Month(), targetTime.Day(), 0, 0, 0, 0, loc)

	dayEnd := dayStart.AddDate(0, 0, 1)

	dailyCount, err := ps.spotRepository.CountDailyReservations(ctx, res.UserID, dayStart, dayEnd)
	if err != nil {
		return 0, err
	}
	if dailyCount >= 3 {
		return 0, domain.ErrReservationLimitExceeded
	}

	userReservations, err := ps.spotRepository.UserHasOverlappingReservations(ctx, res.UserID, res.PlannedStart, res.PlannedEnd)

	if userReservations > 0 {
		return 0, domain.ErrUserHasOverlappingReservation
	}

	user, err := ps.spotRepository.GetUserData(ctx, res.UserID)
	if err != nil {
		return 0, err
	}
	if user.CenterID != spot.CenterID {
		return 0, domain.ErrUserFromDifferentCenter
	}

	if spot.RestrictionGroup != domain.CategoryNone && user.Category != spot.RestrictionGroup {
		return 0, domain.ErrNoAccessToSpot
	}

	id, err := ps.spotRepository.CreateReservation(ctx, reservation)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (ps *ParkingService) GetFloorPlan(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error) {
	plan, err := ps.spotRepository.GetFloorPlan(ctx, centerID, floorLevel)
	if err != nil {
		return nil, err
	}
	return plan, nil
}
