package ports

import (
	"context"
	"smart-parking-system/internal/domain"
	"time"
)

type SpotRepository interface {
	GetSpotsWithStatus(ctx context.Context, centerID int) ([]domain.ParkingSpot, error)
	GetSpotWithStatusByID(ctx context.Context, centerID, spotID int) (*domain.ParkingSpot, error)
	GetByID(ctx context.Context, spotID int) (*domain.ParkingSpot, error)
	GetFloorPlanMetadata(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error)
	GetSpotsByFloorID(ctx context.Context, floorID int) ([]domain.ParkingSpot, error)
}

type UserRepository interface {
	GetByID(ctx context.Context, userID int) (*domain.User, error)
	GetByLogin(ctx context.Context, login string) (*domain.User, error)
	SetDefaultCar(ctx context.Context, userID int, newCarID *int) error
	GetByIDForUpdate(ctx context.Context, userID int) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	GetUsersByCenterID(ctx context.Context, centerID int) ([]domain.User, error)
}

type CarRepository interface {
	GetByUserID(ctx context.Context, userID int) ([]domain.Car, error)
	Create(ctx context.Context, car domain.Car) (int, error)
	GetByID(ctx context.Context, ID int) (*domain.Car, error)
	GetByIDForUpdate(ctx context.Context, ID int) (*domain.Car, error)
	SoftDelete(ctx context.Context, carID, userID int) error
	Update(ctx context.Context, car *domain.Car) error
	GetByUsersIDs(ctx context.Context, userIDs []int) ([]domain.Car, error)
}

type ReservationRepository interface {
	CountDaily(ctx context.Context, userID int, start, end time.Time) (int, error)
	HasOverlapping(ctx context.Context, userID int, start, end time.Time) (int, error)
	Create(ctx context.Context, res *domain.Reservation) (int, error)
	GetByFilter(ctx context.Context, filter domain.ReservationFilter) ([]domain.ReservationInfo, error)
	GetByIDForUpdate(ctx context.Context, ID int) (*domain.ReservationInfo, error)
	ConfirmReservation(ctx context.Context, resID, userID int, start *time.Time) error
	IsSpotOccupied(ctx context.Context, ID int) (bool, error)
	CheckOut(ctx context.Context, resID, userID int, end *time.Time) error
	Cancel(ctx context.Context, resID, userID int) error
	HasActiveReservations(ctx context.Context, carID int) (bool, error)
	CanExtend(ctx context.Context, res *domain.Reservation) (bool, error)
	Extend(ctx context.Context, ID int, newEndTime time.Time) error
	GetExpiredIDs(ctx context.Context, now time.Time) ([]int, error)
	CountRecentNoShows(ctx context.Context, userID int, sinceTime time.Time) (int, error)
	SetNoShow(ctx context.Context, ID int) error
}

type TxManager interface {
	WithinTransaction(ctx context.Context, f func(ctx context.Context) error) error
}

type BusinessCenterRepository interface {
	GetAll(ctx context.Context) ([]domain.BusinessCenter, error)
	GetFloors(ctx context.Context, ID int) ([]int, error)
}

type AdminLogsRepository interface {
	Create(ctx context.Context, log domain.AdminAuditLog) error
}
