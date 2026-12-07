package parkingLevel

import (
	"parking-lot/parkingSpot"
)

type ParkingLevelService struct {
	repository *ParkingLevelRepository
}

func NewParkingLevelService(repository *ParkingLevelRepository) *ParkingLevelService {
	return &ParkingLevelService{repository: repository}
}

func (pls *ParkingLevelService) AddParkingLevel(parkingLevelId, parkingLotId string, levelNumber int, parkingSpots []*parkingSpot.ParkingSpot) error {
	pl := &ParkingLevel{
		Id:            parkingLevelId,
		ParkingLotId:  parkingLotId,
		LevelNumber:   levelNumber,
		ParkingSpots:  parkingSpots,
	}
	pls.repository.store[parkingLevelId] = pl
	return nil
}

func (pls *ParkingLevelService) RemoveParkingLevel(parkingLevelId string) error {
	err := pls.repository.delete(parkingLevelId)
	return err
}

func (pls *ParkingLevelService) GetParkingLevel(parkingLevelId string) (*ParkingLevel, error) {
	pl, err := pls.repository.get(parkingLevelId)
	return pl, err
}

func (pls *ParkingLevelService) AddParkingSpot(parkingLevelId string, parkingSpot *parkingSpot.ParkingSpot) error {
	err := pls.repository.addParkingSpot(parkingLevelId, parkingSpot)
	return err
}

func (pls *ParkingLevelService) RemoveParkingSpot(parkingLevelId string, parkingSpotId string) error {
	err := pls.repository.removeParkingSpot(parkingLevelId, parkingSpotId)
	return err
}