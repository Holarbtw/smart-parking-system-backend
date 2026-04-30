package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"strconv"
	"strings"
)

type ReservationHandler struct {
	reservationService ports.ReservationService
}

func NewReservationHandler(resService ports.ReservationService) *ReservationHandler {
	return &ReservationHandler{reservationService: resService}
}

// @Summary Creates booking reservation
// @Description Creates a reservation. For 'hold' type, start_time and end_time are ignored (set to 1 hour from now).
// @Description For 'schedule' type, both time fields are needed.
// @Tags reservations
// @Accept json
// @Produce json
// @Param X-User-Id header int true "User ID for temporary authorization"
// @Param input body ReservationRequest true "Reservation Details"
// @Success 201 {object} createReservation "Reservation created successfully"
// @Failure 400 {string} string "Invalid input (bad interval, past date, etc.)"
// @Failure 403 {string} string "Permission denied (different BC or category)"
// @Failure 409 {string} string "Conflict (spot busy or user busy)"
// @Failure 500 {string} string "Internal server error"
// @Router /reservations [post]
func (handler *ReservationHandler) CreateReservation(w http.ResponseWriter, req *http.Request) {
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "invalid content type", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()
	var reservation ReservationRequest
	err := json.NewDecoder(req.Body).Decode(&reservation)
	if err != nil {
		http.Error(w, "malformed json", http.StatusBadRequest)
		return
	}
	if reservation.SpotID <= 0 {
		http.Error(w, "invalid spot id", http.StatusBadRequest)
		return
	}

	if reservation.CarID <= 0 {
		http.Error(w, "invalid car id", http.StatusBadRequest)
		return
	}

	if reservation.Type == domain.ResTypeSchedule {
		if reservation.StartTime == nil || reservation.EndTime == nil {
			http.Error(w, "time cannot be null for schedule reservation", http.StatusBadRequest)
			return
		}
	}
	// Пока нет авторизации, айди юзера берётся из заголовка
	userID, _ := strconv.Atoi(req.Header.Get("X-User-Id"))

	r := &domain.Reservation{
		UserID: userID,
		SpotID: reservation.SpotID,
		CarID:  reservation.CarID,
		Type:   domain.ReservationType(reservation.Type),
	}

	if reservation.Type == domain.ResTypeSchedule {
		r.PlannedStart = *reservation.StartTime
		r.PlannedEnd = *reservation.EndTime
	}

	id, err := handler.reservationService.CreateReservation(req.Context(), *r)

	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createReservation{ID: id})
}
