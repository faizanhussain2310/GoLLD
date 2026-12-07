package parkingLot

import "parking-lot/parkingLevel"

type ParkingLot struct {
	Id string
	Name string
	ParkingLevels []*parkingLevel.ParkingLevel
}
