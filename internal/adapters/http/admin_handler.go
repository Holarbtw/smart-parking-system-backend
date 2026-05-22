package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type AdminHandler struct {
	bcService      ports.BusinessCenterService
	adminService   ports.AdminService
	parkingService ports.ParkingService
	resService     ports.ReservationService
	logsService    ports.AdminLogsService
}

func NewAdminHandler(
	bcService ports.BusinessCenterService,
	adminService ports.AdminService,
	parkingService ports.ParkingService,
	resService ports.ReservationService,
	logsService ports.AdminLogsService,
) *AdminHandler {
	return &AdminHandler{
		bcService:      bcService,
		adminService:   adminService,
		parkingService: parkingService,
		resService:     resService,
		logsService:    logsService,
	}
}

// @Summary Returns all business centers
// @Tags Admin - Business Centers
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} BusinessCenterHttp "Business centers"
// @Failure 403 {object} ErrorResponse "Forbidden  (Admin only)"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /admin/business-centers [get]
func (handler *AdminHandler) GetAllBC(w http.ResponseWriter, req *http.Request) {
	businessCenters, err := handler.bcService.GetAll(req.Context())
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response := make([]BusinessCenterHttp, len(businessCenters))

	for i, bc := range businessCenters {
		response[i] = mapBCtoResponse(&bc)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(&response)

}

// @Summary Returns all users from business center
// @Description Gets a list of all users and their cars associated with a specific business center
// @Tags Admin - Business Centers
// @Produce json
// @Security ApiKeyAuth
// @Param bc_id path int true "Business Center ID"
// @Success 200 {array} UserProfileResponse "Users profiles with cars"
// @Failure 400 {object} ErrorResponse "Invalid business center ID format"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden (Admin only)"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /admin/business-centers/{bc_id}/users [get]
func (handler *AdminHandler) GetUsersByCenterID(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		errorJSON(w, "invalid business center id format", http.StatusBadRequest)
		return
	}

	usersWithCars, err := handler.adminService.GetUsersWithCarsByCenterID(req.Context(), bcID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response := make([]UserProfileResponse, len(usersWithCars))

	for i, u := range usersWithCars {
		response[i] = mapToUserProfile(u.User, u.Cars)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// @Summary List all parking spots with their current occupants
// @Description Returns a complete list of parking spots for a specific business center. If a spot is currently occupied, it includes the active reservation details, along with the user and car information.
// @Tags Admin - Spots
// @Produce json
// @Security ApiKeyAuth
// @Param bc_id path int true "Business center ID"
// @Success 200 {array} AdminSpotResponse "List of spots with occupancy details"
// @Failure 400 {object} ErrorResponse "Invalid business center ID format"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Business center not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /admin/business-centers/{bc_id}/spots [get]
func (handler *AdminHandler) GetSpots(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		errorJSON(w, "invalid business center id format", http.StatusBadRequest)
		return
	}
	data, err := handler.parkingService.GetSpots(req.Context(), bcID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	spots := make([]AdminSpotResponse, len(data))

	for i, d := range data {
		spots[i] = mapToAdminSpot(d)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(spots)

}

// @Summary Parking spot with current occupant
// @Tags Admin - Spots
// @Produce json
// @Security ApiKeyAuth
// @Param bc_id path int true "business center id"
// @Param id path int true "parking spot id"
// @Success 200 {object} AdminSpotResponse "Parking spot with current occupant"
// @Failure 400 {object} ErrorResponse "Invalid business center id or spot id format"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Parking spot not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /admin/business-centers/{bc_id}/spots/{id} [get]
func (handler *AdminHandler) GetSpotById(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		errorJSON(w, "invalid business center id format", http.StatusNotFound)
		return
	}

	idStr := chi.URLParam(req, "id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		errorJSON(w, "invalid id format", http.StatusBadRequest)
		return
	}

	spot, err := handler.parkingService.GetSpot(req.Context(), bcID, id)

	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response := mapToAdminSpot(*spot)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// @Summary Floor plan and list of all parking spots with their current occupants
// @Tags Admin - Spots
// @Produce json
// @Security ApiKeyAuth
// @Param bc_id path int true "business center id"
// @Param floor path int true "floor level"
// @Success 200 {object} AdminFloorPlan "Floor plan"
// @Failure 400 {object} ErrorResponse "Invalid business center id or floor format"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Floor not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /admin/business-centers/{bc_id}/floors/{floor} [get]
func (handler *AdminHandler) GetFloorPlan(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		errorJSON(w, "invalid business center id format", http.StatusBadRequest)
		return
	}

	floorStr := chi.URLParam(req, "floor")

	floorLevel, err := strconv.Atoi(floorStr)
	if err != nil {
		errorJSON(w, "invalid floor format", http.StatusBadRequest)
		return
	}

	floorPlan, err := handler.parkingService.GetFloorPlan(req.Context(), bcID, floorLevel)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	floorResponse := AdminFloorPlan{
		Level:         floorLevel,
		SvgBackground: floorPlan.SvgBackground,
		ViewBox:       floorPlan.ViewBox,
	}

	spots := make([]AdminSpotResponse, len(floorPlan.Spots))
	for i, s := range floorPlan.Spots {
		spots[i] = mapToAdminSpot(s)
	}

	floorResponse.Spots = spots
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(floorResponse)
}

// @Summary Get user's reservation history
// @Description Returns a list of reservations for the chosen user.
// @Description Supports pagination (limit/offset) and filtering by status.
// @Tags Admin - Reservations
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "user id"
// @Param limit query int false "Max number of records to return (default 10, max 100)"
// @Param offset query int false "Number of records to skip (default 0)"
// @Param status query string false "Filter by status. Multiple statuses can be comma-separated. Example: planned,active"
// @Success 200 {array} UserReservationHttp "List of user reservations"
// @Failure 400 {object} ErrorResponse"Invalid query parameters (limit or offset is not a number)"
// @Failure 404 {object} ErrorResponse"User not found"
// @Failure 500 {object} ErrorResponse"Internal server error"
// @Router /admin/users/{id}/reservations [get]
func (h *AdminHandler) GetUserReservations(w http.ResponseWriter, req *http.Request) {
	idStr := chi.URLParam(req, "id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		errorJSON(w, "invalid user id format", http.StatusBadRequest)
		return
	}

	query := req.URL.Query()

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

	reservations, err := h.adminService.GetUserReservations(req.Context(), filter)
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

// @Summary Get spot's reservation history
// @Description Returns a list of reservations for the chosen parking spot.
// @Description Supports pagination (limit/offset) and filtering by status.
// @Tags Admin - Reservations
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "spot id"
// @Param limit query int false "Max number of records to return (default 10, max 100)"
// @Param offset query int false "Number of records to skip (default 0)"
// @Param status query string false "Filter by status. Multiple statuses can be comma-separated. Example: planned,active"
// @Success 200 {array} UserReservationHttp "List of spot reservations"
// @Failure 400 {object} ErrorResponse"Invalid query parameters (limit or offset is not a number)"
// @Failure 404 {object} ErrorResponse"Spot not found"
// @Failure 500 {object} ErrorResponse"Internal server error"
// @Router /admin/spots/{id}/reservations [get]
func (h *AdminHandler) GetSpotReservations(w http.ResponseWriter, req *http.Request) {
	idStr := chi.URLParam(req, "id")
	spotID, err := strconv.Atoi(idStr)
	if err != nil {
		errorJSON(w, "invalid spot id format", http.StatusBadRequest)
		return
	}

	query := req.URL.Query()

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
		SpotID:   &spotID,
		Statuses: statuses,
		Limit:    limit,
		Offset:   offset,
	}

	reservations, err := h.adminService.GetSpotReservations(req.Context(), filter)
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

// @Summary Create a reservation for user or check-in directly
// @Description Manages the creation of a parking session by admin. Behavior depends on the `reservation_type`:
// @Description - `schedule`: Advance booking. `start_time` and `end_time` are required.
// @Description - `hold`: Temporary spot hold. Time fields are ignored (server sets +1 hour).
// @Description - `drive_in`: Spontaneous ad-hoc entry. Time fields are ignored (status is immediately `active`, server sets limit to end of day).
// @Tags Admin - Reservations
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body AdminReservationRequest true "Reservation Details"
// @Success 201 {object} map[string]int "Successfully created. Returns ID, e.g., {\"id\": 123}"
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid type, interval too small, or past date"
// @Failure 403 {object} ErrorResponse "Forbidden: Permission denied (different BC or category mismatch)"
// @Failure 409 {object} ErrorResponse "Conflict: Spot is occupied or user has overlapping reservations"
// @Failure 429 {object} ErrorResponse "Too Many Requests: User's daily parking limit exceeded (3 per day)"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /admin/reservations [post]
func (h *AdminHandler) CreateReservation(w http.ResponseWriter, req *http.Request) {
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		errorJSON(w, "invalid content type", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()
	var reservation AdminReservationRequest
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

	r := &domain.Reservation{
		UserID: reservation.UserID,
		SpotID: reservation.SpotID,
		CarID:  reservation.CarID,
		Type:   domain.ReservationType(reservation.Type),
	}

	if reservation.Type == domain.ResTypeSchedule {
		r.PlannedStart = *reservation.StartTime
		r.PlannedEnd = *reservation.EndTime
	}

	createdRes, err := h.resService.CreateReservation(req.Context(), *r)

	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	payload := struct {
		ID           int       `json:"id"`
		UserID       int       `json:"user_id"`
		SpotID       int       `json:"spot_id"`
		CarID        int       `json:"car_id"`
		Status       string    `json:"status"`
		Type         string    `json:"type"`
		PlannedStart time.Time `json:"planned_start"`
		PlannedEnd   time.Time `json:"planned_end"`
	}{
		ID:           createdRes.ID,
		UserID:       createdRes.UserID,
		SpotID:       createdRes.SpotID,
		CarID:        createdRes.CarID,
		Status:       string(createdRes.Status),
		Type:         string(createdRes.Type),
		PlannedStart: createdRes.PlannedStart,
		PlannedEnd:   createdRes.PlannedEnd,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		slog.Error("failed to marshal audit payload", "err", err)
	} else {
		authInfo, _ := getAuthInfo(req)
		auditEntry := domain.AdminAuditLog{
			AdminID:    authInfo.UserID,
			ActionType: domain.ActionTypeCreate,
			EntityID:   createdRes.ID,
			EntityType: domain.EntityTypeReservation,
			NewValues:  payloadBytes,
		}

		go func() {
			if err := h.logsService.Create(context.Background(), auditEntry); err != nil {
				slog.Error("failed to save admin audit log to database", "err", err)
			}
		}()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createReservation{createdRes.ID})
}
