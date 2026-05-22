package domain

import (
	"encoding/json"
	"time"
)

type AdminAuditLog struct {
	ID         int64
	AdminID    int
	ActionType ActionType
	EntityID   int
	EntityType EntityType
	OldValues  json.RawMessage
	NewValues  json.RawMessage
	Reason     *string
	CreatedAt  time.Time
}

type EntityType string
type ActionType string

const (
	EntityTypeReservation EntityType = "RESERVATION"
	EntityTypeSpot        EntityType = "SPOT"
	EntityTypeUser        EntityType = "USER"
	EntityTypeCar         EntityType = "CAR"
)

const (
	ActionTypeCreate ActionType = "CREATE"
	ActionTypeUpdate ActionType = "UPDATE"
	ActionTypeDelete ActionType = "DELETE"
	ActionTypeCancel ActionType = "CANCEL"
)
