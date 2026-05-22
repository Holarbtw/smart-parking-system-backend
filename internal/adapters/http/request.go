package http

import (
	"smart-parking-system/internal/domain"
	"time"
)

type ReservationRequest struct {
	SpotID int `json:"spot_id"`
	CarID  int `json:"car_id"`

	// Type of reservation: 'hold' (1 hour from now) or 'schedule' (specific interval)
	Type domain.ReservationType `json:"reservation_type" enums:"hold,schedule,drive_in"`

	// Start time. Needed for 'schedule', ignored for 'hold'
	StartTime *time.Time `json:"start_time,omitempty" example:"2025-06-01T10:00:00Z"`

	// End time. Needed for 'schedule', ignored for 'hold'
	EndTime *time.Time `json:"end_time,omitempty" example:"2025-06-01T12:00:00Z"`
}

type AdminReservationRequest struct {
	ReservationRequest
	UserID int `json:"user_id"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type UpdateReservationRequest struct {
	Status domain.ReservationStatus `json:"status"`
}

func (r *UpdateReservationRequest) Validate() error {
	switch r.Status {
	case "active", "completed", "cancelled":
		return nil
	default:
		return domain.ErrInvalidReservationStatus
	}
}

type CarRequest struct {
	PlateNumber string `json:"plate_number"`
	Brand       string `json:"brand"`
	Model       string `json:"model"`
	Color       string `json:"color"`
}

type UpdateCarRequest struct {
	PlateNumber *string `json:"plate_number,omitempty"`
	Brand       *string `json:"brand,omitempty"`
	Model       *string `json:"model,omitempty"`
	Color       *string `json:"color,omitempty"`
}

type UpdateUserRequest struct {
	PhoneNumber *string `json:"phone_number,omitempty"`
	Email       *string `json:"email,omitempty"`
	HasRemote   *bool   `json:"has_remote,omitempty"`
}
