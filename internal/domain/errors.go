package domain

import "errors"

var ErrSpotNotFound = errors.New("parking spot not found")
var ErrNoSpotsForBusinessCenter = errors.New("there are no spots for this business center")
var ErrSpotIsAlreadyBooked = errors.New("this spot already is booked")
var ErrUserNotFound = errors.New("user not found")
var ErrUserFromDifferentCenter = errors.New("user from different business center")
var ErrNoAccessToSpot = errors.New("you don't have access to this spot")
var ErrInvalidResInterval = errors.New("invalid reservation interval")
var ErrInvalidResType = errors.New("invalid reservation type")
var ErrReservationInPast = errors.New("cannot create reservation in the past")
var ErrReservationTooFarInFuture = errors.New("reservation start time is too far in the future")
var ErrUserHasOverlappingReservation = errors.New("user already has an active reservation for this time interval")
var ErrIntervalTooSmall = errors.New("booking interval is too short")
var ErrFloorNotFound = errors.New("floor not found")
var ErrNoSpotsForFloor = errors.New("there are no spots for this floor")
var ErrReservationLimitExceeded = errors.New("you exceeded daily reservation limit")
