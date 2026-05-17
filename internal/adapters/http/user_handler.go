package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"strings"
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
// @Success 200 {object} UserProfileResponse
// @Router /users/me [get]
func (handler *UserHandler) GetMe(w http.ResponseWriter, req *http.Request) {

	auth, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userID := auth.UserID

	user, cars, err := handler.service.GetMyProfile(req.Context(), userID)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	resp := UserProfileResponse{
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
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// @Summary Update user's data
// @Tags Users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body UpdateUserRequest true "New user data"
// @Success 200 {object} UserHttp
// @Failure 400 {object} ErrorResponse "Bad Request: Invalid email, phone number, malformed json"
// @Failure 401 {object} ErrorResponse "Unauthorized: Missing or invalid token"
// @Failure 404 {object} ErrorResponse "Not found: User not found"
// @Failure 409 {object} ErrorResponse "Conflict: Such email already exists"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users/me [patch]
func (handler *UserHandler) Update(w http.ResponseWriter, req *http.Request) {
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		errorJSON(w, "invalid content type", http.StatusBadRequest)
		return
	}

	defer req.Body.Close()

	var updateUser UpdateUserRequest

	err := json.NewDecoder(req.Body).Decode(&updateUser)
	if err != nil {
		errorJSON(w, "malformed json", http.StatusBadRequest)
		return
	}

	authInfo, ok := getAuthInfo(req)
	if !ok {
		errorJSON(w, "invalid or missing token", http.StatusUnauthorized)
		return
	}

	user := mapUpdateUserToDomain(updateUser)
	user.ID = authInfo.UserID

	updatedUser, err := handler.service.Update(req.Context(), user)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	response := mapUserToResponse(updatedUser)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
