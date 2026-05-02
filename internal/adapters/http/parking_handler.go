package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type ParkingHandler struct {
	service ports.ParkingService
}

func NewParkingHandler(service ports.ParkingService) *ParkingHandler {
	return &ParkingHandler{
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
func (handler *ParkingHandler) GetSpots(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		http.Error(w, "invalid business center id format", http.StatusBadRequest)
		return
	}
	data, err := handler.service.GetSpots(req.Context(), bcID)
	if err != nil {
		handleDetailedError(w, req, err)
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
func (handler *ParkingHandler) GetSpotById(w http.ResponseWriter, req *http.Request) {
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
		handleDetailedError(w, req, err)
		return
	}

	// Пока нет авторизации юзер всегда админ
	userRole := domain.RoleAdmin

	response := mapSpotToResponse(*spot, userRole)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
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
func (handler *ParkingHandler) GetFloorPlan(w http.ResponseWriter, req *http.Request) {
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
		handleDetailedError(w, req, err)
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
				ID:          s.OccupiedBy.ID,
				FirstName:   s.OccupiedBy.FirstName,
				LastName:    s.OccupiedBy.LastName,
				Email:       s.OccupiedBy.Email,
				PhoneNumber: s.OccupiedBy.PhoneNumber,
				Category:    string(s.OccupiedBy.Category),
				HasRemote:   s.OccupiedBy.HasRemote,
			}

			resp.Car = &CarHttp{
				ID:          s.OccupiedByCar.ID,
				PlateNumber: s.OccupiedByCar.PlateNumber,
				Brand:       s.OccupiedByCar.Brand,
				Model:       s.OccupiedByCar.Model,
				Color:       s.OccupiedByCar.Color,
			}
		}

		if s.CurrentReservation != nil {
			resp.Reservation = &SpotReservationHttp{
				PlannedEnd: &s.CurrentReservation.PlannedEnd,
			}
		}
	}
	return resp
}
