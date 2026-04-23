package services

import (
	"context"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"time"
)

const bookingFutureLimitDays = 3
const clockSkewGracePeriod = 1 * time.Minute
const minBookingTime = 1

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

	switch res.Type {
	case domain.ResTypeHold:
		reservation.PlannedStart = time.Now()
		reservation.PlannedEnd = time.Now().Add(time.Hour)
	case domain.ResTypeSchedule:
		if res.PlannedEnd.Sub(res.PlannedStart) <= 0 {
			return 0, domain.ErrInvalidResInterval
		}

		if res.PlannedEnd.Sub(res.PlannedStart) <= time.Hour*minBookingTime {
			return 0, domain.ErrIntervalTooSmall
		}
		if res.PlannedStart.Add(clockSkewGracePeriod).Before(time.Now()) {
			return 0, domain.ErrReservationInPast
		}
		if time.Until(res.PlannedStart) >= time.Hour*24*bookingFutureLimitDays {
			return 0, domain.ErrReservationTooFarInFuture
		}
		reservation.PlannedStart = res.PlannedStart
		reservation.PlannedEnd = res.PlannedEnd
	default:
		return 0, domain.ErrInvalidResType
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
