package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"strings"
)

type CarHandler struct {
	carService ports.CarService
}

func NewCarHandler(carService ports.CarService) *CarHandler {
	return &CarHandler{
		carService: carService,
	}
}

// @Summary Create new user's car
// @Tags Cars
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body CarRequest true "Car data"
// @Success 201 {object} CarCreationResponse "Successfully created. Returns ID, e.g., {\"id\": 123}"
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid JSON or incorrect license plate format"
// @Failure 401 {object} ErrorResponse "Unauthorized: Missing or invalid token"
// @Failure 409 {object} ErrorResponse "Conflict: Car with this plate number already exists"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users/me/cars [post]
func (handler *CarHandler) Create(w http.ResponseWriter, req *http.Request) {
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		errorJSON(w, "invalid content type", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	var car CarRequest
	err := json.NewDecoder(req.Body).Decode(&car)
	if err != nil {
		errorJSON(w, "malformed json", http.StatusBadRequest)
		return
	}

	authInfo, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	domainCar := domain.Car{
		UserID:      authInfo.UserID,
		PlateNumber: car.PlateNumber,
		Brand:       car.Brand,
		Model:       car.Model,
		Color:       car.Color,
	}

	id, err := handler.carService.Create(req.Context(), domainCar)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(CarCreationResponse{id})
}
