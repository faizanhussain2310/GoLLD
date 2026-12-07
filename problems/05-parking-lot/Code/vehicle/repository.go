package vehicle

import (
	"errors"
)

var (
	ErrVehicleNotFound = errors.New("vehicle not found")
	ErrVehicleAlreadyExists = errors.New("vehicle already exists")
	ErrInvalidVehicle = errors.New("invalid vehicle")	
)

type VehicleRepository struct {
	store map[string]*Vehicle
}

func NewVehicleRepository() *VehicleRepository {
	return &VehicleRepository{
		store: make(map[string]*Vehicle),
	}
}

func (vr *VehicleRepository) save(v *Vehicle) error {
	if _, ok := vr.store[v.Id]; ok {
		return ErrVehicleAlreadyExists
	}
	vr.store[v.Id] = v
	return nil
}

func (vr *VehicleRepository) get(id string) (*Vehicle, error) {
	vehicle, ok := vr.store[id]
	if !ok {
		return nil, ErrVehicleNotFound
	}
	return vehicle, nil
}

func (vr *VehicleRepository) delete(id string) error {
	if _, ok := vr.store[id]; !ok {
		return ErrVehicleNotFound
	}
	delete(vr.store, id)
	return nil
}

