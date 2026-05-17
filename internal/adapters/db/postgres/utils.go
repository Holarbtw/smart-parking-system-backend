package postgres

import (
	"context"
	"smart-parking-system/internal/domain"

	"github.com/jmoiron/sqlx"
)

func getTx(ctx context.Context) *sqlx.Tx {
	if tx, ok := ctx.Value(txKey{}).(*sqlx.Tx); ok {
		return tx
	}
	return nil
}

func mapRowToCar(row carRow) domain.Car {
	car := domain.Car{
		ID:          row.ID,
		UserID:      row.UserID,
		PlateNumber: row.PlateNumber,
		Brand:       row.Brand,
		Model:       row.Model,
		Color:       row.Color,
	}

	return car
}

func mapRowToSpot(row spotRow) *domain.ParkingSpot {
	spot := &domain.ParkingSpot{
		ID:               row.ID,
		CenterID:         row.CenterID,
		Label:            row.Label,
		Floor:            row.Floor,
		RestrictionGroup: domain.Category(row.RestrictionGroup),
		X:                row.X,
		Y:                row.Y,
		W:                row.W,
		H:                row.H,
	}

	if row.UserID != nil {
		spot.OccupiedBy = &domain.User{
			ID:          *row.UserID,
			FirstName:   *row.FirstName,
			LastName:    *row.LastName,
			Email:       *row.Email,
			PhoneNumber: *row.PhoneNumber,
			Category:    domain.Category(*row.Category),
			HasRemote:   *row.HasRemote,
		}

		if *row.ResStatus == "active" {
			spot.Status = domain.SpotStatusOccupied
		} else {
			spot.Status = domain.SpotStatusBooked
		}
	} else {
		spot.Status = domain.SpotStatusFree
	}

	if row.CarID != nil {
		spot.OccupiedByCar = &domain.Car{
			ID:          *row.CarID,
			PlateNumber: *row.PlateNumber,
			Brand:       *row.Brand,
			Model:       *row.Model,
			Color:       *row.Color,
		}
	}

	if row.PlannedEnd != nil {
		spot.CurrentReservation = &domain.Reservation{
			PlannedEnd: *row.PlannedEnd,
		}
	}
	return spot
}

func mapRowToReservationInfo(row resInfoRow) domain.ReservationInfo {
	res := domain.ReservationInfo{
		Reservation: domain.Reservation{
			ID:             row.ID,
			SpotID:         row.SpotID,
			CarID:          row.CarID,
			UserID:         row.UserID,
			Status:         row.Status,
			Type:           row.Type,
			PlannedStart:   row.PlannedStart,
			PlannedEnd:     row.PlannedEnd,
			ActualStart:    row.ActualStart,
			ActualEnd:      row.ActualEnd,
			CreatedAt:      row.CreatedAt,
			ExtensionCount: row.ExtensionCount,
		},
		SpotLabel: row.SpotLabel,
	}
	return res
}

func mapRowToReservation(row resRow) *domain.Reservation {
	res := &domain.Reservation{
		ID:           row.ID,
		CarID:        row.CarID,
		UserID:       row.UserID,
		Status:       row.Status,
		Type:         row.Type,
		PlannedStart: row.PlannedStart,
		PlannedEnd:   row.PlannedEnd,
		ActualStart:  row.ActualStart,
		ActualEnd:    row.ActualEnd,
	}
	return res
}

func mapRowToBusinessCenter(row bcRow) domain.BusinessCenter {
	bc := domain.BusinessCenter{
		ID:       row.ID,
		Name:     row.Name,
		Address:  row.Address,
		TimeZone: row.TimeZone,
	}
	return bc
}

func mapRowToUser(row userRow) domain.User {
	user := domain.User{
		ID:           row.ID,
		FirstName:    row.FirstName,
		LastName:     row.LastName,
		Login:        row.Login,
		PasswordHash: row.PasswordHash,
		PhoneNumber:  row.PhoneNumber,
		Email:        row.Email,
		CenterID:     row.CenterID,
		Role:         row.Role,
		DefaultCarID: row.DefaultCarID,
		Category:     domain.Category(row.Category),
		HasRemote:    row.HasRemote,
	}
	return user
}
