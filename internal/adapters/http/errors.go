package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"smart-parking-system/internal/domain"

	"github.com/go-chi/chi/v5/middleware"
)

func errorJSON(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

func handleDetailedError(w http.ResponseWriter, req *http.Request, err error) {
	if err == nil {
		return
	}

	reqID := middleware.GetReqID(req.Context())
	var clientError domain.ClientError

	if errors.As(err, &clientError) {
		slog.Warn("client error",
			"err", err.Error(),
			"req_id", reqID,
			"status", clientError.StatusCode,
		)

		errorJSON(w, clientError.Message, clientError.StatusCode)
		return
	}

	errorJSON(w, "internal server error", http.StatusInternalServerError)
}
