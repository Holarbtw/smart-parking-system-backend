package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"strconv"
)

type UserHandler struct {
	service ports.UserService
}

func NewUserHandler(userService ports.UserService) *UserHandler {
	return &UserHandler{service: userService}
}

// @Summary Get current user profile
// @Tags users
// @Produce json
// @Param X-User-Id header int true "User ID"
// @Success 200 {object} UserMeResponse
// @Router /users/me [get]
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.Atoi(r.Header.Get("X-User-Id"))

	user, cars, err := h.service.GetMyProfile(r.Context(), userID)
	if err != nil {
		handleDetailedError(w, r, err)
		return
	}

	resp := UserMeResponse{
		User: UserHttp{
			ID:          user.ID,
			FirstName:   user.FirstName,
			LastName:    user.LastName,
			Email:       user.Email,
			PhoneNumber: user.PhoneNumber,
			CenterID:    user.CenterID,
			Category:    string(user.Category),
		},
		Cars: make([]CarHttp, len(cars)),
	}

	for i, c := range cars {
		resp.Cars[i] = CarHttp{
			ID:          c.ID,
			PlateNumber: c.PlateNumber,
			Brand:       c.Brand,
			Model:       c.Model,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
