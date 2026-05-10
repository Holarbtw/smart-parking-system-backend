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

// @Summary Changes user's default car
// @Tags Cars
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "car id"
// @Success 204 "Successfully changed user's default car"
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid car id"
// @Failure 401 {object} ErrorResponse "Unauthorized: Missing or invalid token"
// @Failure 404 {object} ErrorResponse "Not found: Car not found or doesn't belong to user"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users/me/cars/{id}/default [patch]
func (handler *CarHandler) SetDefault(w http.ResponseWriter, req *http.Request) {
	idStr := chi.URLParam(req, "id")
	carID, err := strconv.Atoi(idStr)
	if err != nil {
		errorJSON(w, "invalid id type", http.StatusBadRequest)
		return
	}

	authInfo, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	err = handler.carService.MakeDefault(req.Context(), carID, authInfo.UserID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Deletes user's car
// @Description Soft deletes the car. If the deleted car was set as default, the user's default car is set to null.
// @Tags Cars
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "car id"
// @Success 204 "Successfully deleted user's car"
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid car id"
// @Failure 401 {object} ErrorResponse "Unauthorized: Missing or invalid token"
// @Failure 404 {object} ErrorResponse "Not found: Car not found or doesn't belong to user"
// @Failure 409 {object} ErrorResponse "Conflict: Car is currently used in an active or planned reservation"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users/me/cars/{id} [delete]
func (handler *CarHandler) Delete(w http.ResponseWriter, req *http.Request) {
	idStr := chi.URLParam(req, "id")
	carID, err := strconv.Atoi(idStr)
	if err != nil {
		errorJSON(w, "invalid id type", http.StatusBadRequest)
		return
	}

	authInfo, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	err = handler.carService.Delete(req.Context(), carID, authInfo.UserID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Update user's car data
// @Tags Cars
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "car id"
// @Param input body UpdateCarRequest true "Car data"
// @Success 200 {object} CarHttp "Successfully updated user's car"
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid car id"
// @Failure 401 {object} ErrorResponse "Unauthorized: Missing or invalid token"
// @Failure 404 {object} ErrorResponse "Not found: Car not found or doesn't belong to user"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users/me/cars/{id} [patch]
func (handler *CarHandler) Update(w http.ResponseWriter, req *http.Request) {
	idStr := chi.URLParam(req, "id")
	carID, err := strconv.Atoi(idStr)
	if err != nil {
		errorJSON(w, "invalid id type", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	var updateCar UpdateCarRequest

	err = json.NewDecoder(req.Body).Decode(&updateCar)
	if err != nil {
		errorJSON(w, "malformed json", http.StatusBadRequest)
		return
	}

	authInfo, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	car := mapUpdateCarToDomain(updateCar)
	car.ID = carID
	car.UserID = authInfo.UserID

	newCar, err := handler.carService.Update(req.Context(), car)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	updatedCar := CarHttp{
		ID:          newCar.ID,
		PlateNumber: newCar.PlateNumber,
		Brand:       newCar.Brand,
		Model:       newCar.Model,
		Color:       newCar.Color,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(&updatedCar)
}
