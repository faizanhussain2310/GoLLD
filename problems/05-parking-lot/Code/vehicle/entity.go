package vehicle

type Vehicle struct {
	Id string
	LicensePlate string
	VehicleType VehicleType
}

type VehicleType string

const (
	CarVehicleType   VehicleType = "car"
	TruckVehicleType VehicleType = "truck"
	MotorcycleType   VehicleType = "motorcycle"
)

type CarVehicle struct {
	Vehicle
}


type TruckVehicle struct {
	Vehicle
}


type MotorcycleVehicle struct {
	Vehicle
}

