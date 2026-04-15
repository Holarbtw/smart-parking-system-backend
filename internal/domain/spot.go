package domain

type SpotStatus string

const (
	SpotStatusFree     SpotStatus = "free"
	SpotStatusBooked   SpotStatus = "booked"
	SpotStatusOccupied SpotStatus = "occupied"
)

type ParkingSpot struct {
	ID               int
	CenterID         int
	Label            string
	Floor            int
	Status           SpotStatus
	RestrictionGroup Category

	CurrentReservation *Reservation
	OccupiedBy         *User
	OccupiedByCar      *Car
}
