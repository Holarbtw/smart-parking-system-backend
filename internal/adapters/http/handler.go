package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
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

	spots := make([]ParkingSpotsHttp, len(data))

	for i, r := range data {
		spots[i] = ParkingSpotsHttp{
			Id:         r.Id,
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
