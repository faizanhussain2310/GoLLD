package parkingLot

import (
	"parking-lot/parkingLevel"
	"parking-lot/parkingSpot"
	"parking-lot/vehicle"
)

type ParkingLotService struct {
	repository *ParkingLotRepository
}

func NewParkingLotService(repository *ParkingLotRepository) *ParkingLotService {
	return &ParkingLotService{
		repository: repository,
	}
}

func (pls *ParkingLotService) CreateParkingLot(id, name string, parkingLevels []*parkingLevel.ParkingLevel) error {
	parkingLot := &ParkingLot{
		Id:            id,
		Name:          name,
		ParkingLevels: parkingLevels,
	}

	err := pls.repository.Save(parkingLot)
	if err != nil {
		return err
	}
	return nil
}

func (pls *ParkingLotService) DeleteParkingLot(id string) error {
	err := pls.repository.Delete(id)
	if err != nil {
		return err
	}
	return nil
}

func (pls *ParkingLotService) GetParkingLot(id string) (*ParkingLot, error) {
	parkingLot, err := pls.repository.Get(id)
	if err != nil {
		return nil, err
	}
	return parkingLot, nil
}

func (pls *ParkingLotService) AddParkingLevel(parkingLotId string, parkingLevel *parkingLevel.ParkingLevel) error {
	err := pls.repository.AddParkingLevel(parkingLotId, parkingLevel)
	if err != nil {
		return err
	}
	return nil
}

func (pls *ParkingLotService) RemoveParkingLevel(parkingLotId string, parkingLevel *parkingLevel.ParkingLevel) error {
	err := pls.repository.RemoveParkingLevel(parkingLotId, parkingLevel)
	if err != nil {
		return err
	}
	return nil
}

func (pls *ParkingLotService) GetValidParkingSpot(parkingLot *ParkingLot, vehicleType vehicle.VehicleType) (*parkingSpot.ParkingSpot, error) {
	for _, level := range parkingLot.ParkingLevels {
		for _, spot := range level.ParkingSpots {
			if spot.VehicleId == "" && spot.VehicleType == vehicleType {
				return spot, nil
			}
		}
	}
	return nil, nil
}
