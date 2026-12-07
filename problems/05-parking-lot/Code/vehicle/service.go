package vehicle

type VehicleService struct {
	repository *VehicleRepository
}

func NewVehicleService(repository *VehicleRepository) *VehicleService {
	return &VehicleService{repository: repository}
}

func (vs *VehicleService) AddVehicle(id, license string, vehicleType VehicleType) error {
	vehicle := &Vehicle{
		Id:          id,
		LicensePlate: license,
		VehicleType: vehicleType,
	}
	err := vs.repository.save(vehicle)
	return err
}

func (vs *VehicleService) GetVehicle(id string) (*Vehicle, error) {
	vehicle, err := vs.repository.get(id)
	return vehicle, err
}

func (vs *VehicleService) RemoveVehicle(id string) error {
	err := vs.repository.delete(id)
	return err
}


