package services

import (
	"context"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"time"
)
const bookingFutureLimitDays = 3
const clockSkewGracePeriod = 1 * time.Minute
// Нужно добавить минимум и максимум для интервалов брони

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

func (ps *ParkingService) CreateReservation(ctx context.Context, res domain.Reservation) error{
	reservation := &domain.Reservation{
		ID : res.ID,
		UserID: res.UserID,
		CarID: res.CarID,
		Status: res.Status,
		Type: res.Type,
	}

	switch res.Type {
	case domain.ResTypeHold:
		reservation.PlannedStart = time.Now()
		reservation.PlannedEnd = time.Now().Add(time.Hour)
	case domain.ResTypeSchedule:
		if res.PlannedEnd.Sub(res.PlannedStart) <= 0{
			return domain.ErrInvalidResInterval
		}
		if res.PlannedStart.Add(clockSkewGracePeriod).Before(time.Now()){
			return domain.ErrReservationInPast
		}
		if time.Until(res.PlannedStart)>= time.Hour * 24 * bookingFutureLimitDays{
			return domain.ErrReservationTooFarInFuture
		}
		reservation.PlannedStart = res.PlannedStart
		reservation.PlannedEnd = res.PlannedEnd
	default:
		return domain.ErrInvalidResType
	}

	

	err := ps.spotRepository.CreateReservation(ctx, reservation)
	if err != nil {
		return err
	}	
	
	return nil
}
