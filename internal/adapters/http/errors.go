package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"smart-parking-system/internal/domain"

	"github.com/go-chi/chi/v5/middleware"
)

func errorJSON(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

func handleDetailedError(w http.ResponseWriter, req *http.Request, err error) {
	if err == nil {
		return
	}

	switch {
	// Ошибка 400 Bad Request
	case errors.Is(err, domain.ErrInvalidResInterval),
		errors.Is(err, domain.ErrReservationInPast),
		errors.Is(err, domain.ErrReservationTooFarInFuture),
		errors.Is(err, domain.ErrInvalidResType),
		errors.Is(err, domain.ErrIntervalTooSmall),
		errors.Is(err, domain.ErrCheckInTooEarly),
		errors.Is(err, domain.ErrReservationExpired),
		errors.Is(err, domain.ErrInvalidReservationStatus),
		errors.Is(err, domain.ErrReservationNotStarted):
		errorJSON(w, err.Error(), http.StatusBadRequest)

	// Ошибка 401 Unauthorized
	case errors.Is(err, domain.ErrInvalidCredentials),
		errors.Is(err, domain.ErrInvalidToken):
		errorJSON(w, err.Error(), http.StatusUnauthorized)

	// Ошибка 404 Not Found
	case errors.Is(err, domain.ErrSpotNotFound),
		errors.Is(err, domain.ErrFloorNotFound),
		errors.Is(err, domain.ErrUserNotFound),
		errors.Is(err, domain.ErrReservationNotFound):
		errorJSON(w, err.Error(), http.StatusNotFound)

	// Ошибка 403 Forbidden
	case errors.Is(err, domain.ErrNoAccessToSpot),
		errors.Is(err, domain.ErrUserFromDifferentCenter),
		errors.Is(err, domain.ErrReservationOwnerMismatch),
		errors.Is(err, domain.ErrCarNotOwnedByUser):
		errorJSON(w, err.Error(), http.StatusForbidden)

	// Ошибка 409 Conflict
	case errors.Is(err, domain.ErrSpotIsAlreadyBooked),
		errors.Is(err, domain.ErrUserHasOverlappingReservation),
		errors.Is(err, domain.ErrSpotOccupied),
		errors.Is(err, domain.ErrStateConflict):
		errorJSON(w, err.Error(), http.StatusConflict)

	// Ошибка 500
	default:
		slog.Error("internal server error",
			"err", err,
			"req_id", middleware.GetReqID(req.Context()),
		)
		errorJSON(w, "internal server error", http.StatusInternalServerError)
	}
}
