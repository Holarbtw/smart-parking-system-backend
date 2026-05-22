package ports

import (
	"context"
	"smart-parking-system/internal/domain"
	"time"
)

type ParkingService interface {
	GetSpots(ctx context.Context, centerID int) ([]domain.ParkingSpot, error)
	GetSpot(ctx context.Context, centerID, id int) (*domain.ParkingSpot, error)
	GetFloorPlan(ctx context.Context, centerID, floorLevel int) (*domain.FloorPlan, error)
}

type UserService interface {
	GetMyProfile(ctx context.Context, userID int) (*domain.User, []domain.Car, error)
	Update(ctx context.Context, user *domain.UserUpdateDTO) (*domain.User, error)
}

type ReservationService interface {
	CreateReservation(ctx context.Context, res domain.Reservation) (*domain.Reservation, error)
	GetByFilter(ctx context.Context, filter domain.ReservationFilter) ([]domain.ReservationInfo, error)
	Confirm(ctx context.Context, resID int, userID int) (string, error)
	CheckOut(ctx context.Context, resID int, userID int) (string, error)
	Cancel(ctx context.Context, resID, userID int) error
	Extend(ctx context.Context, resID, userID int) (*time.Time, error)
	ProcessExpiredReservations(ctx context.Context)
}

type AuthService interface {
	Login(ctx context.Context, login, password string) (string, error)
	ParseToken(tokenString string) (*domain.UserClaims, error)
}

type CarService interface {
	Create(ctx context.Context, car domain.Car) (int, error)
	MakeDefault(ctx context.Context, carID, userID int) error
	Delete(ctx context.Context, carID, userID int) error
	Update(ctx context.Context, newCar *domain.CarUpdateDTO) (*domain.Car, error)
}

type BusinessCenterService interface {
	GetAll(ctx context.Context) ([]domain.BusinessCenter, error)
	GetFloors(ctx context.Context, ID int) ([]int, error)
}

type AdminService interface {
	GetUsersWithCarsByCenterID(ctx context.Context, centerID int) ([]domain.UserWithCars, error)
	GetUserReservations(ctx context.Context, filter domain.ReservationFilter) ([]domain.ReservationInfo, error)
	GetSpotReservations(ctx context.Context, filter domain.ReservationFilter) ([]domain.ReservationInfo, error)
}

type AdminLogsService interface {
	Create(ctx context.Context, log domain.AdminAuditLog) error
}
