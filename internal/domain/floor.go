package domain

type FloorPlan struct {
	ID            int
	SvgBackground string
	ViewBox       string
	Spots         []ParkingSpot
}
