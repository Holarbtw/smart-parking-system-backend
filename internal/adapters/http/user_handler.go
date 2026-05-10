package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
)

type UserHandler struct {
	service ports.UserService
}

func NewUserHandler(userService ports.UserService) *UserHandler {
	return &UserHandler{service: userService}
}

// @Summary Get current user profile
// @Tags Users
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} UserMeResponse
// @Router /users/me [get]
func (h *UserHandler) GetMe(w http.ResponseWriter, req *http.Request) {

	auth, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userID := auth.UserID

	user, cars, err := h.service.GetMyProfile(req.Context(), userID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	resp := UserMeResponse{
		User: UserHttp{
			ID:          user.ID,
			Login:       user.Login,
			FirstName:   user.FirstName,
			LastName:    user.LastName,
			Email:       user.Email,
			PhoneNumber: user.PhoneNumber,
			Role:        user.Role,
			CenterID:    user.CenterID,
			Category:    string(user.Category),
		},
		Cars: make([]CarHttp, len(cars)),
	}

	for i, c := range cars {
		isDefault := (user.DefaultCarID != nil && *user.DefaultCarID == c.ID)

		resp.Cars[i] = CarHttp{
			ID:          c.ID,
			PlateNumber: c.PlateNumber,
			Brand:       c.Brand,
			Model:       c.Model,
			Color:       c.Color,
			IsDefault:   &isDefault,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
