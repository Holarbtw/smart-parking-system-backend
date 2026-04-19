package http

import "time"

type ParkingSpotHttp struct {
	ID               int    `json:"spot_id"`
	CenterId         int    `json:"center_id"`
	Floor            int    `json:"floor"`
	Label            string `json:"label"`
	Status           string `json:"status"`
	RestrictionGroup string `json:"restriction_group"`

	User        *UserHttp        `json:"user,omitempty"`
	Car         *CarHttp         `json:"car,omitempty"`
	Reservation *ReservationHttp `json:"reservation,omitempty"`
}

type UserHttp struct {
	UserID      int    `json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Category    string `json:"category"`
	HasRemote   bool   `json:"has_remote"`
}

type CarHttp struct {
	CarID       int    `json:"car_id"`
	PlateNumber string `json:"plate_number"`
	BrandModel  string `json:"brand_model,omitempty"`
}

type ReservationHttp struct {
	PlannedEnd *time.Time `json:"planned_end,omitempty"`
}

type createReservation struct {
	ID int `json:"reservation_id"`
}
