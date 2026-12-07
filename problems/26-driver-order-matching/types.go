package main

import (
	"errors"
	"sync"
	"sync/atomic"
)

var (
	ErrDriverNotFound    = errors.New("driver not found")
	ErrOrderNotFound     = errors.New("order not found")
	ErrNoEligibleDriver  = errors.New("no eligible driver; order queued as PENDING")
	ErrDriverUnavailable = errors.New("driver already on an order")
	ErrInvalidRating     = errors.New("rating must be between 1.0 and 5.0")
	ErrInvalidTransition = errors.New("invalid order state transition")
)

var (
	driverIDCounter atomic.Int64
	orderIDCounter  atomic.Int64
)

func nextDriverID() int { return int(driverIDCounter.Add(1)) }
func nextOrderID() int  { return int(orderIDCounter.Add(1)) }

type DriverStatus int
type OrderStatus int

const (
	DriverOffline DriverStatus = iota
	DriverAvailable
	DriverOnOrder
)

const (
	OrderPending OrderStatus = iota
	OrderAssigned
	OrderCompleted
	OrderCancelled
)

type Location struct {
	Lat, Lng float64
}

type Driver struct {
	ID       int
	Rating   float64
	Status   DriverStatus
	Location Location

	mu sync.Mutex
}

type Order struct {
	ID       int
	IsVIP    bool
	Pickup   Location
	Drop     Location
	Status   OrderStatus
	DriverID int
}
