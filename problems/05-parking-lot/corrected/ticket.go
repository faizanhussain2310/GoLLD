package main

import (
	"fmt"
	"time"
)

// Ticket is issued on entry. It captures the vehicle and slot details.
// It is an immutable value type (no pointer receivers).
type Ticket struct {
	ID        string
	Vehicle   Vehicle
	SlotID    string
	FloorID   string
	EnteredAt time.Time
}

func (t Ticket) String() string {
	return fmt.Sprintf(
		"Ticket[%s] Vehicle[%s] Slot[%s] Floor[%s] Entered[%s]",
		t.ID,
		t.Vehicle.LicensePlate,
		t.SlotID,
		t.FloorID,
		t.EnteredAt.Format("15:04:05"),
	)
}

// AllocationStrategy decides which slot a vehicle gets.
type AllocationStrategy interface {
	FindSlot(lot *ParkingLot, v Vehicle) (*Slot, error)
}

// FirstAvailable allocates the first free slot that fits the vehicle.
type FirstAvailable struct{}

func (fa *FirstAvailable) FindSlot(lot *ParkingLot, v Vehicle) (*Slot, error) {
	allowedTypes := slotTypesForVehicle(v)
	for _, floor := range lot.Floors {
		slot, err := floor.FindAnyFree(allowedTypes)
		if err == nil {
			return slot, nil
		}
	}
	return nil, ErrLotFull
}

// slotTypesForVehicle returns compatible slot types in priority order.
func slotTypesForVehicle(v Vehicle) []SlotType {
	switch v.Type {
	case Motorcycle:
		return []SlotType{MotorcycleSlot}
	case Car:
		if v.IsHandicapped {
			return []SlotType{HandicappedSlot, CompactSlot, LargeSlot}
		}
		if v.IsEV {
			return []SlotType{EVSlot}
		}
		return []SlotType{CompactSlot, LargeSlot}
	case Truck:
		return []SlotType{LargeSlot}
	default:
		return []SlotType{}
	}
}
