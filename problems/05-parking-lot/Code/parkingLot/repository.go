package parkingLot

import (
	"errors"
	"parking-lot/parkingLevel"
)

var (
	ErrAlreadyExists             = errors.New("parking lot already exists")
	ErrNotFound                  = errors.New("parking lot not found")
	ErrParkingLevelAlreadyExists = errors.New("parking level already exists")
)

type ParkingLotRepository struct {
	store map[string]*ParkingLot
}

func NewParkingLotRepository() *ParkingLotRepository {
	return &ParkingLotRepository{
		store: make(map[string]*ParkingLot),
	}
}

func (plr *ParkingLotRepository) Save(parkingLot *ParkingLot) error {
	if _, ok := plr.store[parkingLot.Id]; ok {
		return ErrAlreadyExists
	}
	plr.store[parkingLot.Id] = parkingLot
	return nil
}

func (plr *ParkingLotRepository) Delete(id string) error {
	if _, ok := plr.store[id]; !ok {
		return ErrNotFound
	}
	delete(plr.store, id)
	return nil
}

func (plr *ParkingLotRepository) Get(id string) (*ParkingLot, error) {
	parkingLot, ok := plr.store[id]
	if !ok {
		return nil, ErrNotFound
	}
	return parkingLot, nil
}

func (plr *ParkingLotRepository) isParkingLevelAvailable(parkingLotId string, parkingLevel *parkingLevel.ParkingLevel) (bool, error) {
	parkingLot, ok := plr.store[parkingLotId]
	if !ok {
		return false, ErrNotFound
	}
	for _, level := range parkingLot.ParkingLevels {
		if level.Id == parkingLevel.Id {
			return true, nil
		}
	}
	return false, nil
}

func (plr *ParkingLotRepository) AddParkingLevel(parkingLotId string, parkingLevel *parkingLevel.ParkingLevel) error {
	parkingLot, ok := plr.store[parkingLotId]
	if !ok {
		return ErrNotFound
	}

	isAvailable, err := plr.isParkingLevelAvailable(parkingLotId, parkingLevel)
	if err != nil {
		return err
	}
	if isAvailable {
		return ErrParkingLevelAlreadyExists
	}
	parkingLot.ParkingLevels = append(parkingLot.ParkingLevels, parkingLevel)
	return nil
}

func (plr *ParkingLotRepository) RemoveParkingLevel(parkingLotId string, parkingLevel *parkingLevel.ParkingLevel) error {
	parkingLot, ok := plr.store[parkingLotId]
	if !ok {
		return ErrNotFound
	}
	for i, level := range parkingLot.ParkingLevels {
		if level.Id == parkingLevel.Id {
			parkingLot.ParkingLevels = append(parkingLot.ParkingLevels[:i], parkingLot.ParkingLevels[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}
