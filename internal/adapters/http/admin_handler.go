package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type AdminHandler struct {
	bcService      ports.BusinessCenterService
	adminService   ports.AdminService
	parkingService ports.ParkingService
}

func NewAdminHandler(
	bcService ports.BusinessCenterService,
	adminService ports.AdminService,
	parkingService ports.ParkingService,
) *AdminHandler {
	return &AdminHandler{
		bcService:      bcService,
		adminService:   adminService,
		parkingService: parkingService,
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
