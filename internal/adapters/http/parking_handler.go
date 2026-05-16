package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type ParkingHandler struct {
	parkingService ports.ParkingService
	bcService      ports.BusinessCenterService
}

func NewParkingHandler(parkingService ports.ParkingService, bcService ports.BusinessCenterService) *ParkingHandler {
	return &ParkingHandler{
		parkingService: parkingService,
		bcService:      bcService,
	}
}

// @Summary Returns all parking spots
// @Tags Spots
// @Produce json
// @Security ApiKeyAuth
// @Param bc_id path int true "business center id"
// @Success 200 {array} ParkingSpotHttp "List of spots"
// @Failure 400 {object} ErrorResponse "Invalid business center id format"
// @Failure 404 {object} ErrorResponse "Business center not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /business-centers/{bc_id}/spots [get]
func (handler *ParkingHandler) GetSpots(w http.ResponseWriter, req *http.Request) {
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

	spots := make([]ParkingSpotHttp, len(data))

	auth, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userRole := auth.Role

	for i, d := range data {
		spots[i] = mapSpotToResponse(d, userRole)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(spots)

}

// @Summary Returns parking spot by id
// @Tags Spots
// @Produce json
// @Security ApiKeyAuth
// @Param bc_id path int true "business center id"
// @Param id path int true "parking spot id"
// @Success 200 {object} ParkingSpotHttp "Parking spot"
// @Failure 400 {object} ErrorResponse "Invalid business center id or spot id format"
// @Failure 404 {object} ErrorResponse "Parking spot not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /business-centers/{bc_id}/spots/{id} [get]
func (handler *ParkingHandler) GetSpotById(w http.ResponseWriter, req *http.Request) {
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

	auth, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userRole := auth.Role

	response := mapSpotToResponse(*spot, userRole)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// @Summary Returns floor plan with all spots
// @Tags Spots
// @Produce json
// @Security ApiKeyAuth
// @Param bc_id path int true "business center id"
// @Param floor path int true "floor level"
// @Success 200 {object} FloorPlanHttp "Floor plan"
// @Failure 400 {object} ErrorResponse "Invalid business center id or floor format"
// @Failure 404 {object} ErrorResponse "Floor not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /business-centers/{bc_id}/floors/{floor} [get]
func (handler *ParkingHandler) GetFloorPlan(w http.ResponseWriter, req *http.Request) {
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

	floorResponse := FloorPlanHttp{
		Level:         floorLevel,
		SvgBackground: floorPlan.SvgBackground,
		ViewBox:       floorPlan.ViewBox,
	}

	auth, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userRole := auth.Role

	spots := make([]ParkingSpotHttp, len(floorPlan.Spots))
	for i, s := range floorPlan.Spots {
		spots[i] = mapSpotToResponse(s, userRole)
	}

	floorResponse.Spots = spots
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(floorResponse)
}

// @Summary Returns all business center's floors
// @Tags Spots
// @Produce json
// @Security ApiKeyAuth
// @Param bc_id path int true "business center id"
// @Success 200 {array} Floor "Floors"
// @Failure 400 {object} ErrorResponse "Invalid business center id"
// @Failure 404 {object} ErrorResponse "Business center not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /business-centers/{bc_id}/floors [get]
func (handler *ParkingHandler) GetFloors(w http.ResponseWriter, req *http.Request) {
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		errorJSON(w, "invalid business center id format", http.StatusBadRequest)
		return
	}

	floors, err := handler.bcService.GetFloors(req.Context(), bcID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response := make([]Floor, len(floors))

	for i, f := range floors {
		response[i] = Floor{f}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
