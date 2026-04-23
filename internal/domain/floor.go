package domain

type FloorPlan struct {
	SvgBackground string
	ViewBox       string
	Spots         []ParkingSpot
}
