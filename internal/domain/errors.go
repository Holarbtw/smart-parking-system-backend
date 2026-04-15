package domain

import "errors"

var ErrSpotNotFound = errors.New("parking spot not found")
var ErrNoSpotsForBusinessCenter = errors.New("there are no spots for this business center")
