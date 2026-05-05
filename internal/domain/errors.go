package domain

import "errors"

var (
	ErrSpotNotFound                  = errors.New("parking spot not found")
	ErrNoSpotsForBusinessCenter      = errors.New("there are no spots for this business center")
	ErrSpotIsAlreadyBooked           = errors.New("this spot already is booked")
	ErrUserNotFound                  = errors.New("user not found")
	ErrUserFromDifferentCenter       = errors.New("user from different business center")
	ErrNoAccessToSpot                = errors.New("you don't have access to this spot")
	ErrInvalidResInterval            = errors.New("invalid reservation interval")
	ErrInvalidResType                = errors.New("invalid reservation type")
	ErrReservationInPast             = errors.New("cannot create reservation in the past")
	ErrReservationTooFarInFuture     = errors.New("reservation start time is too far in the future")
	ErrUserHasOverlappingReservation = errors.New("user already has an active reservation for this time interval")
	ErrIntervalTooSmall              = errors.New("booking interval is too short")
	ErrFloorNotFound                 = errors.New("floor not found")
	ErrNoSpotsForFloor               = errors.New("there are no spots for this floor")
	ErrReservationLimitExceeded      = errors.New("you exceeded daily reservation limit")
	ErrReservationOwnerMismatch      = errors.New("this reservation belongs to another user")
	ErrReservationExpired            = errors.New("this reservation expired")
	ErrCheckInTooEarly               = errors.New("it's too early for check-in")
	ErrInvalidReservationStatus      = errors.New("invalid reservations status for check-in")
	ErrSpotOccupied                  = errors.New("this spot is still occupied")
	ErrReservationNotFound           = errors.New("reservation not found")
	ErrReservationNotStarted         = errors.New("this reservation hasn't started yet")
)
