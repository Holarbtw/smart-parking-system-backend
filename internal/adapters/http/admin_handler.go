package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type AdminHandler struct {
	bcService    ports.BusinessCenterService
	adminService ports.AdminService
}

func NewAdminHandler(bcService ports.BusinessCenterService, adminService ports.AdminService) *AdminHandler {
	return &AdminHandler{
		bcService:    bcService,
		adminService: adminService,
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
