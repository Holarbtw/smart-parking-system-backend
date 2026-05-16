package domain

import "net/http"

type ClientError struct {
	Message    string
	StatusCode int
}

func (e ClientError) Error() string {
	return e.Message
}

var (
	// 400 Bad Request
	ErrInvalidResInterval        = ClientError{Message: "invalid reservation interval", StatusCode: http.StatusBadRequest}
	ErrInvalidResType            = ClientError{Message: "invalid reservation type", StatusCode: http.StatusBadRequest}
	ErrReservationInPast         = ClientError{Message: "cannot create reservation in the past", StatusCode: http.StatusBadRequest}
	ErrReservationTooFarInFuture = ClientError{Message: "reservation start time is too far in the future", StatusCode: http.StatusBadRequest}
	ErrIntervalTooSmall          = ClientError{Message: "booking interval is too short", StatusCode: http.StatusBadRequest}
	ErrCheckInTooEarly           = ClientError{Message: "it's too early for check-in", StatusCode: http.StatusBadRequest}
	ErrReservationExpired        = ClientError{Message: "this reservation expired", StatusCode: http.StatusBadRequest}
	ErrInvalidReservationStatus  = ClientError{Message: "invalid reservations status", StatusCode: http.StatusBadRequest}
	ErrReservationNotStarted     = ClientError{Message: "this reservation hasn't started yet", StatusCode: http.StatusBadRequest}
	ErrInvalidLicensePlateFormat = ClientError{Message: "invalid plate number format", StatusCode: http.StatusBadRequest}
	ErrInvalidEmailAddress       = ClientError{Message: "invalid email address", StatusCode: http.StatusBadRequest}
	ErrInvalidPhoneNumber        = ClientError{Message: "invalid phone number", StatusCode: http.StatusBadRequest}

	// 401 Unauthorized
	ErrInvalidCredentials = ClientError{Message: "invalid login or password", StatusCode: http.StatusUnauthorized}
	ErrInvalidToken       = ClientError{Message: "invalid token", StatusCode: http.StatusUnauthorized}

	// 403 Forbidden
	ErrNoAccessToSpot            = ClientError{Message: "you don't have access to this spot", StatusCode: http.StatusForbidden}
	ErrUserFromDifferentCenter   = ClientError{Message: "user from different business center", StatusCode: http.StatusForbidden}
	ErrReservationOwnerMismatch  = ClientError{Message: "this reservation belongs to another user", StatusCode: http.StatusForbidden}
	ErrCarNotOwnedByUser         = ClientError{Message: "this car does not belong to the user", StatusCode: http.StatusForbidden}
	ErrReservationLimitExceeded  = ClientError{Message: "you exceeded daily reservation limit", StatusCode: http.StatusForbidden}
	ErrResExtensionLimitExceeded = ClientError{Message: "you exceeded extension limit", StatusCode: http.StatusForbidden}

	// 404 Not Found
	ErrSpotNotFound             = ClientError{Message: "parking spot not found", StatusCode: http.StatusNotFound}
	ErrUserNotFound             = ClientError{Message: "user not found", StatusCode: http.StatusNotFound}
	ErrFloorNotFound            = ClientError{Message: "floor not found", StatusCode: http.StatusNotFound}
	ErrReservationNotFound      = ClientError{Message: "reservation not found", StatusCode: http.StatusNotFound}
	ErrCarNotFound              = ClientError{Message: "car not found", StatusCode: http.StatusNotFound}
	ErrNoSpotsForBusinessCenter = ClientError{Message: "there are no spots for this business center", StatusCode: http.StatusNotFound}
	ErrNoSpotsForFloor          = ClientError{Message: "there are no spots for this floor", StatusCode: http.StatusNotFound}
	ErrBusinessCenterNotFound   = ClientError{Message: "business center not found", StatusCode: http.StatusNotFound}

	// 409 Conflict
	ErrSpotIsAlreadyBooked           = ClientError{Message: "this spot already is booked", StatusCode: http.StatusConflict}
	ErrUserHasOverlappingReservation = ClientError{Message: "user already has an active reservation for this time interval", StatusCode: http.StatusConflict}
	ErrSpotOccupied                  = ClientError{Message: "this spot is still occupied", StatusCode: http.StatusConflict}
	ErrStateConflict                 = ClientError{Message: "reservation state conflict: status changed or record deleted during update", StatusCode: http.StatusConflict}
	ErrLicensePlateExists            = ClientError{Message: "car with this plate number already exists", StatusCode: http.StatusConflict}
	ErrCarHasActiveReservations      = ClientError{Message: "car has active reservations", StatusCode: http.StatusConflict}
	ErrEmailAlreadyExists            = ClientError{Message: "this email address already exists", StatusCode: http.StatusConflict}
	ErrSpotAlreadyBooked             = ClientError{Message: "spot is already booked for the requested time", StatusCode: http.StatusConflict}
)
