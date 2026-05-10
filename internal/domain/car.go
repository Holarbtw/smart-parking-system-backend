package domain

type Car struct {
	ID          int
	UserID      int
	PlateNumber string
	Brand       string
	Model       string
	Color       string
}

type CarUpdateDTO struct {
	ID          int
	UserID      int
	PlateNumber *string
	Brand       *string
	Model       *string
	Color       *string
}
