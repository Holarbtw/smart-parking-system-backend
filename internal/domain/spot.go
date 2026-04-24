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
	X, Y, W, H       int
	Timezone         string

	CurrentReservation *Reservation
	OccupiedBy         *User
	OccupiedByCar      *Car
}
