package http

import "time"

type ParkingSpotHttp struct {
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

	User        *UserHttp        `json:"user,omitempty"`
	Car         *CarHttp         `json:"car,omitempty"`
	Reservation *ReservationHttp `json:"reservation,omitempty"`
}

type UserMeResponse struct {
	User UserHttp  `json:"user"`
	Cars []CarHttp `json:"cars"`
}

type UserHttp struct {
	ID          int    `json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	CenterID    int    `json:"center_id"`
	Category    string `json:"category"`
	HasRemote   bool   `json:"has_remote"`
}

type CarHttp struct {
	ID          int    `json:"car_id"`
	PlateNumber string `json:"plate_number"`
	Brand       string `json:"brand,omitempty"`
	Model       string `json:"model,omitempty"`
	Color       string `json:"color,omitempty"`
}

type ReservationHttp struct {
	PlannedEnd *time.Time `json:"planned_end,omitempty"`
}

type FloorPlanHttp struct {
	Level         int               `json:"floor"`
	SvgBackground string            `json:"svg_background"`
	ViewBox       string            `json:"viewbox"`
	Spots         []ParkingSpotHttp `json:"spots"`
}

type createReservation struct {
	ID int `json:"reservation_id"`
}
