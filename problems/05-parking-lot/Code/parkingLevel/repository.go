package parkingLevel

import (
	"errors"
	"parking-lot/parkingSpot"
)

var (
	ErrAlreadyExists             = errors.New("parking level already exists")
	ErrNotFound                  = errors.New("parking level not found")
	ErrParkingSpotAlreadyExists  = errors.New("parking spot already exists")
	ErrParkingSpotNotFound       = errors.New("parking spot not found")	
)

type ParkingLevelRepository struct {
	store map[string]*ParkingLevel
}

func NewParkingLevelRepository() *ParkingLevelRepository {
	return &ParkingLevelRepository{
		store: make(map[string]*ParkingLevel),
	}
}

func (plr *ParkingLevelRepository) save(parkingLevel *ParkingLevel) error {
	if _, ok := plr.store[parkingLevel.Id]; ok {
		return ErrAlreadyExists
	}
	plr.store[parkingLevel.Id] = parkingLevel
	return nil
}

func (plr *ParkingLevelRepository) delete(id string) error {
	if _, ok := plr.store[id]; !ok {
		return ErrNotFound
	}
	delete(plr.store, id)
	return nil
}

func (plr *ParkingLevelRepository) get(id string) (*ParkingLevel, error) {
	if _, ok := plr.store[id]; !ok {
		return nil, ErrNotFound
	}
	return plr.store[id], nil
}

func (plr *ParkingLevelRepository) isParkingSpotAvailable(parkingLevelId string, parkingSpotId string) (bool, error) {
	if _, ok := plr.store[parkingLevelId]; !ok {
		return false, ErrNotFound
	}
	for _, sppts := range plr.store[parkingLevelId].ParkingSpots {
		if sppts.Id == parkingSpotId {
			return false, nil
		}
	}
	return true, nil
}

func (plr *ParkingLevelRepository) addParkingSpot(parkingLevelId string, parkingSpot *parkingSpot.ParkingSpot) error {
	if _, ok := plr.store[parkingLevelId]; !ok {
		return ErrNotFound
	}
	availble, err := plr.isParkingSpotAvailable(parkingLevelId, parkingSpot.Id)
	if err != nil {
		return err
	}
	if !availble {
		return ErrAlreadyExists
	}
	plr.store[parkingLevelId].ParkingSpots = append(plr.store[parkingLevelId].ParkingSpots, parkingSpot)
	return nil
}

func (plr *ParkingLevelRepository) removeParkingSpot(parkingLevelId string, parkingSpotId string) error {
	if _, ok := plr.store[parkingLevelId]; !ok {
		return ErrNotFound
	}
	availble, err := plr.isParkingSpotAvailable(parkingLevelId, parkingSpotId)
	if err != nil {
		return err
	}
	if !availble {
		return ErrParkingSpotNotFound
	}
	for i, sppts := range plr.store[parkingLevelId].ParkingSpots {
		if sppts.Id == parkingSpotId {
			plr.store[parkingLevelId].ParkingSpots = append(plr.store[parkingLevelId].ParkingSpots[:i], plr.store[parkingLevelId].ParkingSpots[i+1:]...)
			return nil
		}
	}
	return nil
}
