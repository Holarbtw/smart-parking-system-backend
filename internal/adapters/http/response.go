package http

import (
	"smart-parking-system/internal/domain"
	"time"
)

type ReservationMessage string

var (
	MessageConfirmed ReservationMessage = "Reservation confirmed"
	MessageCompleted ReservationMessage = "Reservation ended successfully"
	MessageCancelled ReservationMessage = "Reservation cancelled"
)

type ClientSpotResponse struct {
	ID               int    `json:"spot_id"`
	CenterId         int    `json:"center_id"`
	Floor            int    `json:"floor"`
	Label            string `json:"label"`
	Status           string `json:"status"`
	RestrictionGroup string `json:"restriction_group"`
	X                int    `json:"x"`
	Y                int    `json:"y"`
	W                int    `json:"w"`
	H                int    `json:"h"`
}

type AdminSpotResponse struct {
	ID               int    `json:"spot_id"`
	CenterId         int    `json:"center_id"`
	Floor            int    `json:"floor"`
	Label            string `json:"label"`
	Status           string `json:"status"`
	RestrictionGroup string `json:"restriction_group"`
	X                int    `json:"x"`
	Y                int    `json:"y"`
	W                int    `json:"w"`
	H                int    `json:"h"`

	User        *UserHttp                 `json:"user"`
	Car         *CarHttp                  `json:"car"`
	Reservation *AdminReservationResponse `json:"reservation"`
}

type UserProfileResponse struct {
	User UserHttp  `json:"user"`
	Cars []CarHttp `json:"cars"`
}

type UserHttp struct {
	ID          int             `json:"user_id"`
	Login       string          `json:"login,omitempty"`
	Role        domain.UserRole `json:"role,omitempty"`
	FirstName   string          `json:"first_name"`
	LastName    string          `json:"last_name"`
	Email       string          `json:"email,omitempty"`
	PhoneNumber string          `json:"phone_number,omitempty"`
	CenterID    int             `json:"center_id,omitempty"`
	Category    string          `json:"category"`
	HasRemote   bool            `json:"has_remote"`
}

type CarHttp struct {
	ID          int    `json:"car_id"`
	PlateNumber string `json:"plate_number"`
	Brand       string `json:"brand,omitempty"`
	Model       string `json:"model,omitempty"`
	Color       string `json:"color,omitempty"`
	IsDefault   *bool  `json:"is_default,omitempty"`
}

type AdminReservationResponse struct {
	ReservationID int        `json:"reservation_id"`
	Status        string     `json:"status"`
	PlannedStart  time.Time  `json:"planned_start"`
	PlannedEnd    time.Time  `json:"planned_end"`
	ActualStart   *time.Time `json:"actual_start,omitempty"`
}

type UserReservationHttp struct {
	ID           int                      `json:"id"`
	UserID       int                      `json:"user_id"`
	SpotID       int                      `json:"spot_id"`
	SpotLabel    string                   `json:"spot_label"`
	CarID        int                      `json:"car_id"`
	Status       domain.ReservationStatus `json:"status"`
	Type         domain.ReservationType   `json:"type"`
	PlannedStart time.Time                `json:"planned_start"`
	PlannedEnd   time.Time                `json:"planned_end"`
	ActualStart  *time.Time               `json:"actual_start,omitempty"`
	ActualEnd    *time.Time               `json:"actual_end,omitempty"`
	CreatedAt    time.Time                `json:"created_at"`
}

type ClientFloorPlan struct {
	Level         int                  `json:"floor"`
	SvgBackground string               `json:"svg_background"`
	ViewBox       string               `json:"viewbox"`
	Spots         []ClientSpotResponse `json:"spots"`
}

type AdminFloorPlan struct {
	Level         int                 `json:"floor"`
	SvgBackground string              `json:"svg_background"`
	ViewBox       string              `json:"viewbox"`
	Spots         []AdminSpotResponse `json:"spots"`
}

type createReservation struct {
	ID int `json:"reservation_id"`
}

type ReservationActionResponse struct {
	SpotLabel string             `json:"spot_label,omitempty"`
	Message   ReservationMessage `json:"message"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"error's text"`
}

type CarCreationResponse struct {
	ID int `json:"car_id"`
}

type ExtensionResponse struct {
	NewPlannedEnd time.Time `json:"new_planned_end"`
}

type BusinessCenterHttp struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	TimeZone string `json:"timezone"`
}

type Floor struct {
	Level int `json:"level"`
}
