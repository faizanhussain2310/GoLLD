package main

// ElevatorSystem is the public interface. main.go talks only to this.
type ElevatorSystem interface {
	AddElevator(capacity int) int64
	MakeRequest(sourceFloor, destinationFloor int) error
	GetElevatorStatus(id int64) (ElevatorStatus, error)
}

type elevatorSystemImpl struct {
	manager *ElevatorManager
}

// compile-time check: elevatorSystemImpl must satisfy ElevatorSystem
var _ ElevatorSystem = (*elevatorSystemImpl)(nil)

func NewElevatorSystem() ElevatorSystem {
	return &elevatorSystemImpl{
		manager: CreateElevatorManager(),
	}
}

func (s *elevatorSystemImpl) AddElevator(capacity int) int64 {
	return s.manager.AddElevator(capacity)
}

func (s *elevatorSystemImpl) MakeRequest(sourceFloor, destinationFloor int) error {
	return s.manager.RequestElevator(sourceFloor, destinationFloor)
}

func (s *elevatorSystemImpl) GetElevatorStatus(id int64) (ElevatorStatus, error) {
	return s.manager.GetElevatorStatus(id)
}
