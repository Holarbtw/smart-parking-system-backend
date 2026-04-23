package http

import (
	"errors"
	"log/slog"
	"net/http"
	"smart-parking-system/internal/domain"

	"github.com/go-chi/chi/v5/middleware"
)

func (handler *HttpHandler) handleDetailedError(w http.ResponseWriter, req *http.Request, err error) {
	if err == nil {
		return
	}

	switch {
	// Ошибка 400 Bad Request
	case errors.Is(err, domain.ErrInvalidResInterval),
		errors.Is(err, domain.ErrReservationInPast),
		errors.Is(err, domain.ErrReservationTooFarInFuture),
		errors.Is(err, domain.ErrInvalidResType),
		errors.Is(err, domain.ErrIntervalTooSmall):
		http.Error(w, err.Error(), http.StatusBadRequest)

	// Ошибка 404 Not Found
	case errors.Is(err, domain.ErrSpotNotFound),
		errors.Is(err, domain.ErrFloorNotFound),
		errors.Is(err, domain.ErrUserNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)

	// Ошибка 403 Forbidden
	case errors.Is(err, domain.ErrNoAccessToSpot),
		errors.Is(err, domain.ErrUserFromDifferentCenter):
		http.Error(w, err.Error(), http.StatusForbidden)

	// Ошибка 409 Conflict
	case errors.Is(err, domain.ErrSpotIsAlreadyBooked),
		errors.Is(err, domain.ErrUserHasOverlappingReservation):
		http.Error(w, err.Error(), http.StatusConflict)

	// Ошибка 500
	default:
		slog.Error("unexpected error", "err", err, "req_id", middleware.GetReqID(req.Context()))
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
