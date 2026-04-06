package http

import "time"

type ParkingSpotsHttp struct {
	Id               int        `json:"spot_id"`
	Number           string     `json:"spot_number"`
	Status           string     `json:"status"`
	Floor            int        `json:"floor"`
	CenterId         int        `json:"center_id"`
	EmployeeId       *int       `json:"employee_id,omitempty"`
	CurrentHistoryId *int       `json:"-"`
	ExpiresAt        *time.Time `json:"-"`
}
