package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"strconv"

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

func (handler *HttpHandler) GetSpots(w http.ResponseWriter, req *http.Request) {
	data, err := handler.service.GetSpots(req.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	spots := make([]ParkingSpotHttp, len(data))

	for i, r := range data {
		spots[i] = ParkingSpotHttp{
			ID:         r.ID,
			Number:     r.Number,
			Status:     r.Status,
			Floor:      r.Floor,
			CenterId:   r.CenterId,
			EmployeeId: r.EmployeeId,
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(spots)

}

func (handler *HttpHandler) GetSpotById(w http.ResponseWriter, req *http.Request) {
	idStr := chi.URLParam(req, "id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	spot, err := handler.service.GetSpot(req.Context(), id)

	if err != nil {
		if errors.Is(err, domain.ErrSpotNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := ParkingSpotHttp{
		ID:         spot.ID,
		Number:     spot.Number,
		Status:     spot.Status,
		Floor:      spot.Floor,
		CenterId:   spot.CenterId,
		EmployeeId: spot.EmployeeId,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(&response)
}
