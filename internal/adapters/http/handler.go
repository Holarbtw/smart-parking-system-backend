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
	bcStr := chi.URLParam(req, "bc_id")
	bcID, err := strconv.Atoi(bcStr)
	if err != nil {
		http.Error(w, "invalid business center id format", http.StatusNotFound)
		return
	}
	data, err := handler.service.GetSpots(req.Context(), bcID)
	if err != nil {
		if errors.Is(err, domain.ErrNoSpotsForBusinessCenter) {
			http.Error(w, domain.ErrNoSpotsForBusinessCenter.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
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
		if errors.Is(err, domain.ErrSpotNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Пока нет авторизации юзер всегда админ
	userRole := domain.RoleAdmin

	response := mapSpotToResponse(*spot, userRole)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func mapSpotToResponse(s domain.ParkingSpot, userRole domain.UserRole) ParkingSpotHttp {
	resp := ParkingSpotHttp{
		ID:               s.ID,
		CenterId:         s.CenterID,
		Floor:            s.Floor,
		Label:            s.Label,
		Status:           string(s.Status),
		RestrictionGroup: string(s.RestrictionGroup),
	}

	if s.CurrentReservation != nil {
		resp.Reservation = &ReservationHttp{
			PlannedEnd: &s.CurrentReservation.PlannedEnd,
		}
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
				BrandModel:  s.OccupiedByCar.BrandModel,
			}
		}
	}
	return resp
}
