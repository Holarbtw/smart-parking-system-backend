package http

import (
	"context"
	"log/slog"
	"net/http"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	size, err := rw.ResponseWriter.Write(b)
	rw.size += size
	return size, err
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()

		requestId := middleware.GetReqID(req.Context())

		w.Header().Set("X-Request-ID", requestId)

		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(wrapped, req)

		slog.Info("request processed",
			"request_id", requestId,
			"method", req.Method,
			"path", req.URL.Path,
			"status", wrapped.statusCode,
			"duration", time.Since(start),
			"size", wrapped.size,
		)
	})
}

func NewAuthMiddleware(authService ports.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			authHeader := req.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "invalid token or missing", http.StatusUnauthorized)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			claims, err := authService.ParseToken(tokenString)
			if err != nil {
				handleDetailedError(w, req, err)
				return
			}

			newCtx := context.WithValue(req.Context(), authKey, domain.AuthContext{
				UserID: claims.UserID,
				Role:   claims.Role,
			})

			next.ServeHTTP(w, req.WithContext(newCtx))
		})
	}
}

func AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		authInfo, ok := getAuthInfo(req)
		if !ok {
			errorJSON(w, "invalid or missing token", http.StatusUnauthorized)
			return
		}

		if authInfo.Role != domain.RoleAdmin {
			errorJSON(w, "forbidden", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, req)
	})
}
