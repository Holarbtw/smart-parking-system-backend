package domain

import "time"

// Указатели используются для атрибутов, которые могут отсутствовать
type ParkingSpot struct {
	ID               int
	Number           string
	Status           string
	Floor            int
	CenterId         int
	EmployeeId       *int
	CurrentHistoryId *int
	ExpiresAt        *time.Time
}
