package main

//go:generate stringer -type=SlotType,VehicleType

type SlotType int

const (
	MotorcycleSlot SlotType = iota
	CompactSlot
	LargeSlot
	HandicappedSlot
	EVSlot
)

type VehicleType int

const (
	Motorcycle VehicleType = iota
	Car
	Truck
)
