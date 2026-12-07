package main

import (
	"errors"
	"sync"
	"sync/atomic"
)

var (
	ErrRiderNotFound     = errors.New("rider not found")
	ErrDriverNotFound    = errors.New("driver not found")
	ErrNoDriversNearby   = errors.New("no available drivers nearby")
	ErrRideNotFound      = errors.New("ride not found")
	ErrInvalidTransition = errors.New("invalid ride state transition")
	ErrDriverUnavailable = errors.New("driver already on a ride")
	ErrDriverBusy        = errors.New("driver busy")
)

var (
	riderIDCounter  atomic.Int64
	driverIDCounter atomic.Int64
	rideIDCounter   atomic.Int64
)

func nextRiderID() int  { return int(riderIDCounter.Add(1)) }
func nextDriverID() int { return int(driverIDCounter.Add(1)) }
func nextRideID() int   { return int(rideIDCounter.Add(1)) }

type RiderStatus int
type DriverStatus int
type RideStatus int

const (
	DriverOffline DriverStatus = iota
	DriverAvailable
	DriverOnRide
)

const (
	RideRequested RideStatus = iota
	RideOngoing
	RideCompleted
	RideCancelled
)

type Location struct {
	Lat float64
	Lng float64
}

// Cab is the vehicle a driver operates.
type Cab struct {
	ID    int
	Type  string // MINI, SEDAN, SUV
	Plate string
}

// Rider books rides.
type Rider struct {
	ID   int
	Name string
}

// Driver is the guarded entity: one active ride max, enforced by mu + status.
type Driver struct {
	ID     int
	Name   string
	Cab    Cab
	Status DriverStatus

	mu       sync.Mutex
	location Location
}
