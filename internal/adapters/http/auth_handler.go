package http

import (
	"encoding/json"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"strings"
)

type authKeyType struct{}

var authKey = authKeyType{}

type AuthHandler struct {
	authService ports.AuthService
}

func NewAuthHandler(authService ports.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// @Summary Login user
// @Description Authenticates a user and returns a JWT token.
// @Tags auth
// @Accept json
// @Produce json
// @Param input body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse "Successfully authenticated"
// @Failure 400 {object} ErrorResponse"Invalid input or missing fields"
// @Failure 401 {object} ErrorResponse"Invalid login or password"
// @Failure 500 {object} ErrorResponse"Internal server error"
// @Router /auth/login [post]
func (handler *AuthHandler) Login(w http.ResponseWriter, req *http.Request) {
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		errorJSON(w, "invalid content type", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	var loginRequest LoginRequest
	err := json.NewDecoder(req.Body).Decode(&loginRequest)
	if err != nil {
		errorJSON(w, "malformed json", http.StatusBadRequest)
		return
	}
	if loginRequest.Login == "" || loginRequest.Password == "" {
		errorJSON(w, "login or password cannot be null", http.StatusBadRequest)
		return
	}

	token, err := handler.authService.Login(req.Context(), loginRequest.Login, loginRequest.Password)
	if err != nil {
		handleDetailedError(w, req, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(LoginResponse{
		Token: token,
	})
}
