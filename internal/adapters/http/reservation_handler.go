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
// @Tags reservations
// @Accept json
// @Produce json
// @Param X-User-Id header int true "User ID for temporary authorization (to be replaced by JWT)"
// @Param input body ReservationRequest true "Reservation Details"
// @Success 201 {object} map[string]int "Successfully created. Returns ID, e.g., {\"id\": 123}"
// @Failure 400 {string} string "Bad Request: Invalid type, interval too small, or past date"
// @Failure 403 {string} string "Forbidden: Permission denied (different BC or category mismatch)"
// @Failure 409 {string} string "Conflict: Spot is occupied or user has overlapping reservations"
// @Failure 429 {string} string "Too Many Requests: Daily parking limit exceeded (3 per day)"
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

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createReservation{ID: id})
}

// @Summary Get my reservations
// @Description Returns a list of reservations for the current user.
// @Description Supports pagination (limit/offset) and filtering by status.
// @Tags reservations
// @Produce json
// @Param X-User-Id header int true "User ID for temporary authorization"
// @Param limit query int false "Max number of records to return (default 10, max 100)"
// @Param offset query int false "Number of records to skip (default 0)"
// @Param status query string false "Filter by status. Multiple statuses can be comma-separated. Example: planned,active"
// @Success 200 {array} UserReservationHttp "List of user reservations"
// @Failure 400 {string} string "Invalid query parameters (limit or offset is not a number)"
// @Failure 500 {string} string "Internal server error"
// @Router /reservations/me [get]
func (handler *ReservationHandler) GetMyReservations(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()

	// Пока нет авторизации, айди юзера берётся из заголовка
	userID, _ := strconv.Atoi(req.Header.Get("X-User-Id"))

	limit := 0
	if query.Has("limit") {
		v, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			http.Error(w, "limit must be a number", http.StatusBadRequest)
			return
		}
		limit = v
	}

	offset := 0
	if query.Has("offset") {
		v, err := strconv.Atoi(query.Get("offset"))
		if err != nil {
			http.Error(w, "offset must be a number", http.StatusBadRequest)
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
		UserID:   userID,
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

// @Summary Confirm reservation
// @Description Confirms a planned reservation and sets it to 'active' status.
// @Description Allowed only within a 5-minute window before start until the planned end.
// @Tags reservations
// @Produce json
// @Param X-User-Id header int true "User ID for temporary authorization"
// @Param id path int true "reservation id"
// @Success 200 {object} ReservationActionResponse "Successfully confirmed"
// @Failure 400 {string} string "Bad Request: Invalid reservation id, confirming too early or past date, invalid reservation status"
// @Failure 403 {string} string "Forbidden: Permission belongs to another user"
// @Failure 404 {string} string "Not Found: Reservation not found"
// @Failure 409 {string} string "Conflict: Spot is occupied by someone else"
// @Failure 500 {string} string "Internal server error"
// @Router /reservations/{id}/confirm [post]
func (handler *ReservationHandler) Confirm(w http.ResponseWriter, req *http.Request) {
	strID := chi.URLParam(req, "id")
	ID, err := strconv.Atoi(strID)
	if err != nil {
		http.Error(w, "invalid reservation id format", http.StatusBadRequest)
		return
	}

	// Пока нет авторизации, айди юзера берётся из заголовка
	userID, _ := strconv.Atoi(req.Header.Get("X-User-Id"))

	label, err := handler.reservationService.Confirm(req.Context(), ID, userID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ReservationActionResponse{
		Message:   "Reservation confirmed",
		SpotLabel: label,
	})
}

// @Summary Check-out
// @Description Sets reservation status to 'completed'.
// @Tags reservations
// @Produce json
// @Param X-User-Id header int true "User ID for temporary authorization"
// @Param id path int true "reservation id"
// @Success 200 {object} ReservationActionResponse "Successfully checked-out"
// @Failure 400 {string} string "Bad Request: Invalid reservation id, invalid reservation status"
// @Failure 403 {string} string "Forbidden: Permission belongs to another user"
// @Failure 404 {string} string "Not Found: Reservation not found"
// @Failure 500 {string} string "Internal server error"
// @Router /reservations/{id}/check-out [post]
func (handler *ReservationHandler) CheckOut(w http.ResponseWriter, req *http.Request) {
	strID := chi.URLParam(req, "id")
	ID, err := strconv.Atoi(strID)
	if err != nil {
		http.Error(w, "invalid reservation id format", http.StatusBadRequest)
		return
	}

	// Пока нет авторизации, айди юзера берётся из заголовка
	userID, _ := strconv.Atoi(req.Header.Get("X-User-Id"))

	label, err := handler.reservationService.CheckOut(req.Context(), ID, userID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ReservationActionResponse{
		Message:   "Reservation ended successfully",
		SpotLabel: label,
	})
}

func mapInfoInUserRes(res domain.ReservationInfo) UserReservationHttp {
	r := UserReservationHttp{
		ID:           res.ID,
		SpotID:       res.SpotID,
		SpotLabel:    res.SpotLabel,
		CarID:        res.CarID,
		Status:       res.Status,
		Type:         res.Type,
		PlannedStart: res.PlannedStart,
		PlannedEnd:   res.PlannedEnd,
		ActualStart:  res.ActualStart,
		ActualEnd:    res.ActualEnd,
		CreatedAt:    res.CreatedAt,
	}
	return r
}
