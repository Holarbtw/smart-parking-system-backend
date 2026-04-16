package domain

import "errors"

var ErrSpotNotFound = errors.New("parking spot not found")
var ErrNoSpotsForBusinessCenter = errors.New("there are no spots for this business center")
var ErrSpotIsAlreadyBooked = errors.New("this spot already is booked")
var ErrUserNotFound = errors.New("user not found")
var ErrUserFromDifferentCenter = errors.New("user from different business center")
var ErrNoAccessToSpot = errors.New("you don't have access to this spot")
