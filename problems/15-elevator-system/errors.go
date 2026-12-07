package main

import "errors"

var (
	ErrNoElevatorsAvailable = errors.New("no elevators available")
	ErrElevatorNotFound     = errors.New("elevator not found")
	ErrElevatorQueueFull    = errors.New("elevator queue full")
	ErrFloorOutOfRange      = errors.New("floor out of range")
)
