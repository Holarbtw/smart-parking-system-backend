package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type ReservationHandler struct {
	reservationService ports.ReservationService
}

func NewReservationHandler(resService ports.ReservationService) *ReservationHandler {
	return &ReservationHandler{reservationService: resService}
}

// @Summary Create a reservation or check-in directly
// @Description Manages the creation of a parking session. Behavior depends on the `reservation_type`:
// @Description - `schedule`: Advance booking. `start_time` and `end_time` are required.
// @Description - `hold`: Temporary spot hold. Time fields are ignored (server sets +1 hour).
// @Description - `drive_in`: Spontaneous ad-hoc entry. Time fields are ignored (status is immediately `active`, server sets limit to end of day).
// @Tags Reservations
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body ReservationRequest true "Reservation Details"
// @Success 201 {object} map[string]int "Successfully created. Returns ID, e.g., {\"id\": 123}"
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid type, interval too small, or past date"
// @Failure 403 {object} ErrorResponse "Forbidden: Permission denied (different BC or category mismatch)"
// @Failure 409 {object} ErrorResponse "Conflict: Spot is occupied or user has overlapping reservations"
// @Failure 429 {object} ErrorResponse "Too Many Requests: Daily parking limit exceeded (3 per day)"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /reservations [post]
func (handler *ReservationHandler) CreateReservation(w http.ResponseWriter, req *http.Request) {
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		errorJSON(w, "invalid content type", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()
	var reservation ReservationRequest
	err := json.NewDecoder(req.Body).Decode(&reservation)
	if err != nil {
		errorJSON(w, "malformed json", http.StatusBadRequest)
		return
	}
	if reservation.SpotID <= 0 {
		errorJSON(w, "invalid spot id", http.StatusBadRequest)
		return
	}

	if reservation.CarID <= 0 {
		errorJSON(w, "invalid car id", http.StatusBadRequest)
		return
	}

	if reservation.Type == domain.ResTypeSchedule {
		if reservation.StartTime == nil || reservation.EndTime == nil {
			errorJSON(w, "time cannot be null for schedule reservation", http.StatusBadRequest)
			return
		}
	}

	auth, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userID := auth.UserID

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

	res, err := handler.reservationService.CreateReservation(req.Context(), *r)

	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createReservation{ID: res.ID})
}

// @Summary Get my reservations
// @Description Returns a list of reservations for the current user.
// @Description Supports pagination (limit/offset) and filtering by status.
// @Tags Reservations
// @Produce json
// @Security ApiKeyAuth
// @Param limit query int false "Max number of records to return (default 10, max 100)"
// @Param offset query int false "Number of records to skip (default 0)"
// @Param status query string false "Filter by status. Multiple statuses can be comma-separated. Example: planned,active"
// @Success 200 {array} UserReservationHttp "List of user reservations"
// @Failure 400 {object} ErrorResponse"Invalid query parameters (limit or offset is not a number)"
// @Failure 500 {object} ErrorResponse"Internal server error"
// @Router /reservations/me [get]
func (handler *ReservationHandler) GetMyReservations(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()

	auth, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userID := auth.UserID

	limit := 0
	if query.Has("limit") {
		v, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			errorJSON(w, "limit must be a number", http.StatusBadRequest)
			return
		}
		limit = v
	}

	offset := 0
	if query.Has("offset") {
		v, err := strconv.Atoi(query.Get("offset"))
		if err != nil {
			errorJSON(w, "offset must be a number", http.StatusBadRequest)
			return
		}
		offset = v
	}

	var statuses []domain.ReservationStatus

	if query.Has("status") {
		raw := query["status"]
		for _, paramValue := range raw {
			s := strings.Split(paramValue, ",")
			for _, status := range s {
				if status != "" {
					statuses = append(statuses, domain.ReservationStatus(strings.TrimSpace(status)))
				}
			}
		}
	}

	filter := domain.ReservationFilter{
		UserID:   &userID,
		Statuses: statuses,
		Limit:    limit,
		Offset:   offset,
	}

	reservations, err := handler.reservationService.GetByFilter(req.Context(), filter)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response := make([]UserReservationHttp, len(reservations))

	for i, res := range reservations {
		response[i] = mapInfoInUserRes(res)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

}

// @Summary Confirm, cancel reservation, or check-out
// @Description Manages the status of a reservation. Behavior depends on the `status`:
// @Description - `active`: confirms user's reservation (check-in).
// @Description - `completed`: sets status to completed, if reservation is active (check-out).
// @Description - `cancelled`: cancels a planned reservation.
// @Tags Reservations
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "reservation id"
// @Param input body UpdateReservationRequest true "New reservation status"
// @Success 200 {object} ReservationActionResponse "Successfully confirmed, cancelled, or completed reservation"
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid reservation id, confirming too early or past date, invalid reservation status"
// @Failure 403 {object} ErrorResponse "Forbidden: Permission belongs to another user"
// @Failure 404 {object} ErrorResponse "Not Found: Reservation not found"
// @Failure 409 {object} ErrorResponse "Conflict: Reservation status changed before request"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /reservations/{id} [patch]
func (handler *ReservationHandler) PatchReservation(w http.ResponseWriter, req *http.Request) {
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		errorJSON(w, "invalid content type", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()
	var updateReservation UpdateReservationRequest
	err := json.NewDecoder(req.Body).Decode(&updateReservation)
	if err != nil {
		errorJSON(w, "malformed json", http.StatusBadRequest)
		return
	}

	err = updateReservation.Validate()
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	strID := chi.URLParam(req, "id")
	ID, err := strconv.Atoi(strID)
	if err != nil {
		errorJSON(w, "invalid reservation id format", http.StatusBadRequest)
		return
	}

	auth, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userID := auth.UserID
	var label string
	response := ReservationActionResponse{}

	switch updateReservation.Status {
	case domain.ResStatusActive:
		label, err = handler.reservationService.Confirm(req.Context(), ID, userID)
		response.Message = MessageConfirmed
	case domain.ResStatusCompleted:
		label, err = handler.reservationService.CheckOut(req.Context(), ID, userID)
		response.Message = MessageCompleted
	case domain.ResStatusCancelled:
		err = handler.reservationService.Cancel(req.Context(), ID, userID)
		response.Message = MessageCancelled
	default:
		errorJSON(w, "invalid reservation status", http.StatusBadRequest)
		return
	}

	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response.SpotLabel = label

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// @Summary Extends a 'hold' reservation
// @Description Extends an active 'hold' reservation by a fixed duration. Can only be used once per reservation.
// @Tags Reservations
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Reservation ID"
// @Success 200 {object} ExtensionResponse "Reservation successfully extended, returns new end time"
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid reservation ID, type, or status"
// @Failure 401 {object} ErrorResponse "Unauthorized: Invalid or missing token"
// @Failure 403 {object} ErrorResponse "Forbidden: Not the owner or extension limit exceeded"
// @Failure 404 {object} ErrorResponse "Not Found: Reservation not found"
// @Failure 409 {object} ErrorResponse "Conflict: Spot is already booked for the requested time"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /reservations/{id}/extend [post]
func (handler *ReservationHandler) Extend(w http.ResponseWriter, req *http.Request) {
	idStr := chi.URLParam(req, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		errorJSON(w, "invalid reservation id format", http.StatusBadRequest)
		return
	}

	authInfo, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "invalid or missing token", http.StatusUnauthorized)
		return
	}

	newEndTime, err := handler.reservationService.Extend(req.Context(), id, authInfo.UserID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response := ExtensionResponse{NewPlannedEnd: *newEndTime}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
