package parkingSpot

import (
	"parking-lot/vehicle"
)

type ParkingSpot struct {
	Id string
	VehicleType vehicle.VehicleType
	ParkingLevelId string
	VehicleId string
}

