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

type HttpHandler struct {
	service ports.ParkingService
}

func NewHttpHandler(service ports.ParkingService) *HttpHandler {
	return &HttpHandler{
		service: service,
	}
}

// @Summary Returns all parking spots
// @Tags spots
// @Produce json
// @Param bc_id path int true "business center id"
// @Success 200 {array} ParkingSpotHttp "List of spots"
// @Failure 400 {string} string "Invalid business center id format"
// @Failure 404 {string} string "Business center not found"
// @Failure 500 {string} string "Internal server error"
// @Router /business-centers/{bc_id}/spots [get]
func (handler *HttpHandler) GetSpots(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		http.Error(w, "invalid business center id format", http.StatusBadRequest)
		return
	}
	data, err := handler.service.GetSpots(req.Context(), bcID)
	if err != nil {
		handler.handleDetailedError(w, req, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	spots := make([]ParkingSpotHttp, len(data))

	// Пока нет авторизации юзер всегда админ
	userRole := domain.RoleAdmin

	for i, d := range data {
		spots[i] = mapSpotToResponse(d, userRole)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(spots)

}

// @Summary Returns parking spot by id
// @Tags spots
// @Produce json
// @Param bc_id path int true "business center id"
// @Param id path int true "parking spot id"
// @Success 200 {object} ParkingSpotHttp "Parking spot"
// @Failure 400 {string} string "Invalid business center id or spot id format"
// @Failure 404 {string} string "Parking spot not found"
// @Failure 500 {string} string "Internal server error"
// @Router /business-centers/{bc_id}/spots/{id} [get]
func (handler *HttpHandler) GetSpotById(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		http.Error(w, "invalid business center id format", http.StatusNotFound)
		return
	}

	idStr := chi.URLParam(req, "id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	spot, err := handler.service.GetSpot(req.Context(), bcID, id)

	if err != nil {
		handler.handleDetailedError(w, req, err)
		return
	}

	// Пока нет авторизации юзер всегда админ
	userRole := domain.RoleAdmin

	response := mapSpotToResponse(*spot, userRole)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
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
func (handler *HttpHandler) CreateReservation(w http.ResponseWriter, req *http.Request) {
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

	id, err := handler.service.CreateReservation(req.Context(), *r)

	if err != nil {
		handler.handleDetailedError(w, req, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createReservation{ID: id})
}

// @Summary Returns floor plan with all spots
// @Tags spots
// @Produce json
// @Param bc_id path int true "business center id"
// @Param floor path int true "floor level"
// @Success 200 {object} FloorPlanHttp "Floor plan"
// @Failure 400 {string} string "Invalid business center id or floor format"
// @Failure 404 {string} string "Floor not found"
// @Failure 500 {string} string "Internal server error"
// @Router /business-centers/{bc_id}/floors/{floor} [get]
func (handler *HttpHandler) GetFloorPlan(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		http.Error(w, "invalid business center id format", http.StatusNotFound)
		return
	}

	floorStr := chi.URLParam(req, "floor")

	floorLevel, err := strconv.Atoi(floorStr)
	if err != nil {
		http.Error(w, "invalid floor format", http.StatusBadRequest)
		return
	}

	floorPlan, err := handler.service.GetFloorPlan(req.Context(), bcID, floorLevel)
	if err != nil {
		handler.handleDetailedError(w, req, err)
		return
	}

	floorResponse := FloorPlanHttp{
		Level:         floorLevel,
		SvgBackground: floorPlan.SvgBackground,
		ViewBox:       floorPlan.ViewBox,
	}
	userRole := domain.RoleAdmin

	spots := make([]ParkingSpotHttp, len(floorPlan.Spots))
	for i, s := range floorPlan.Spots {
		spots[i] = mapSpotToResponse(s, userRole)
	}

	floorResponse.Spots = spots
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(floorResponse)
}

func mapSpotToResponse(s domain.ParkingSpot, userRole domain.UserRole) ParkingSpotHttp {
	resp := ParkingSpotHttp{
		ID:               s.ID,
		CenterId:         s.CenterID,
		Floor:            s.Floor,
		Label:            s.Label,
		Status:           string(s.Status),
		RestrictionGroup: string(s.RestrictionGroup),
		X:                s.X,
		Y:                s.Y,
		W:                s.W,
		H:                s.H,
	}

	if userRole == domain.RoleAdmin {
		if s.OccupiedBy != nil {
			resp.User = &UserHttp{
				UserID:      s.OccupiedBy.ID,
				FirstName:   s.OccupiedBy.FirstName,
				LastName:    s.OccupiedBy.LastName,
				Email:       s.OccupiedBy.Email,
				PhoneNumber: s.OccupiedBy.PhoneNumber,
				Category:    string(s.OccupiedBy.Category),
				HasRemote:   s.OccupiedBy.HasRemote,
			}

			resp.Car = &CarHttp{
				CarID:       s.OccupiedByCar.ID,
				PlateNumber: s.OccupiedByCar.PlateNumber,
				Brand:       s.OccupiedByCar.Brand,
				Model:       s.OccupiedByCar.Model,
				Color:       s.OccupiedByCar.Color,
			}
		}

		if s.CurrentReservation != nil {
			resp.Reservation = &ReservationHttp{
				PlannedEnd: &s.CurrentReservation.PlannedEnd,
			}
		}
	}
	return resp
}
