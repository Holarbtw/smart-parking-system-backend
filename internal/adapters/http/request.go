package http

import "time"

type ReservationRequest struct {
	SpotID    int        `json:"spot_id"`
	CarID     int        `json:"car_id"`
	Type      string     `json:"reservation_type"`
	StartTime *time.Time `json:"start_time,omitempty"`
	EndTime   *time.Time `json:"end_time,omitempty"`
}
