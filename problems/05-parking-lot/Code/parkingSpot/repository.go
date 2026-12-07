package parkingSpot

import (
	"errors"
	"parking-lot/vehicle"
)

var (
	ErrParkingSpotNotFound = errors.New("Parking spot not found")
	ErrParkingSpotAlreadyExists = errors.New("Parking spot already exists")
	ErrParkingSpotNotAvailable = errors.New("Parking spot not available")
	ErrParkingLevelNotFound = errors.New("Parking level not found")
)

type ParkingSpotRepository struct {
	store map[string]*ParkingSpot
}

func NewParkingSpotRepository() *ParkingSpotRepository {
	return &ParkingSpotRepository{
		store: make(map[string]*ParkingSpot),
	}
}

func (psr *ParkingSpotRepository) save(spot *ParkingSpot) error {
	if _, ok := psr.store[spot.Id]; ok {
		return ErrParkingSpotAlreadyExists
	}
	psr.store[spot.Id] = spot
	return nil
}

func (psr *ParkingSpotRepository) update(spot *ParkingSpot) error {
	if _, ok := psr.store[spot.Id]; !ok {
		return ErrParkingSpotNotFound
	}
	psr.store[spot.Id] = spot
	return nil
}

func (psr *ParkingSpotRepository) get(id string) (*ParkingSpot, error) {
	spot, ok := psr.store[id]
	if !ok {
		return nil, ErrParkingSpotNotFound
	}
	return spot, nil
}

func (psr *ParkingSpotRepository) delete(id string) error {
	if _, ok := psr.store[id]; !ok {
		return ErrParkingSpotNotFound
	}
	delete(psr.store, id)
	return nil
}

func (psr *ParkingSpotRepository) addVehicle(id string, vehicle *vehicle.Vehicle) error {
	spot, err := psr.get(id)
	if err != nil {
		return err
	}
	if spot.VehicleId != "" {
		return ErrParkingSpotNotAvailable
	}
	spot.VehicleId = vehicle.Id
	return nil
}

func (psr *ParkingSpotRepository) removeVehicle(id string) error {
	spot, err := psr.get(id)
	if err != nil {
		return err
	}
	if spot.VehicleId == "" {
		return ErrParkingSpotNotFound
	}
	spot.VehicleId = ""
	return nil
}

func (psr *ParkingSpotRepository) isEmptySpot(id string) (bool, error) {
	spot, err := psr.get(id)
	if err != nil {
		return false, nil
	}
	return spot.VehicleId == "", nil
}