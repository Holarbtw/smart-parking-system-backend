package domain

import "time"

type ReservationStatus string
type ReservationType string

const (
	ResTypeHold     ReservationType = "hold"
	ResTypeSchedule ReservationType = "schedule"
	ResTypeDriveIn  ReservationType = "drive_in"
)

const (
	ResStatusPlanned   ReservationStatus = "planned"
	ResStatusActive    ReservationStatus = "active"
	ResStatusCompleted ReservationStatus = "completed"
	ResStatusCancelled ReservationStatus = "cancelled"
	ResStatusNoShow    ReservationStatus = "no_show"
)

type Reservation struct {
	ID             int
	UserID         int
	SpotID         int
	CarID          int
	Status         ReservationStatus
	Type           ReservationType
	PlannedStart   time.Time
	PlannedEnd     time.Time
	ActualStart    *time.Time
	ActualEnd      *time.Time
	CreatedAt      time.Time
	ExtensionCount int
}

type ReservationFilter struct {
	UserID   *int
	SpotID   *int
	Statuses []ReservationStatus
	Limit    int
	Offset   int
}

type ReservationInfo struct {
	Reservation
	SpotLabel string
}
