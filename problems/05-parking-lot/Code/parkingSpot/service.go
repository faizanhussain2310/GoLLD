package parkingSpot

import (
	"parking-lot/vehicle"
)

type ParkingSpotService struct {
	repository *ParkingSpotRepository
}

func NewParkingSpotService(repository *ParkingSpotRepository) *ParkingSpotService {
	return &ParkingSpotService{repository: repository}
}

func (pss *ParkingSpotService) AddParkingSpot(parkingSpotId, parkingLevelId, vehicleId string) error {
	spot := &ParkingSpot{
		Id:         parkingSpotId,
		ParkingLevelId: parkingLevelId,
		VehicleId:  vehicleId,
	}
	err := pss.repository.save(spot)
	return err
}

func (pss *ParkingSpotService) RemoveParkingSpot(parkingSpotId string) error {
	err := pss.repository.delete(parkingSpotId)
	return err
}

func (pss *ParkingSpotService) GetParkingSpot(parkingSpotId string) (*ParkingSpot, error) {
	spot, err := pss.repository.get(parkingSpotId)
	return spot, err
}

func (pss *ParkingSpotService) ParkingSpotAvailable(parkingSpotId string) (bool, error) {
	available, err := pss.repository.isEmptySpot(parkingSpotId)
	return available, err
}

func (pss *ParkingSpotService) AddVehicleToParkingSpot(parkingSpotId string, vehicle *vehicle.Vehicle) error {
	err := pss.repository.addVehicle(parkingSpotId, vehicle)
	return err
}

func (pss *ParkingSpotService) RemoveVehicleFromParkingSpot(parkingSpotId string) error {
	err := pss.repository.removeVehicle(parkingSpotId)
	return err
}

