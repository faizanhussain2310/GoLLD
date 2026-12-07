package parkingLevel

import (
	"parking-lot/parkingSpot"
)

type ParkingLevel struct {
	Id string
	ParkingLotId string
	LevelNumber int
	ParkingSpots []*parkingSpot.ParkingSpot
}

