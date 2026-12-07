package main

import (
	"math"
	"sync"
	"time"
)

// Ride has a state machine; only valid transitions are allowed.
// REQUESTED → ONGOING → COMPLETED | CANCELLED
type Ride struct {
	ID         int
	RiderID    int
	DriverID   int
	Status     RideStatus
	Pickup     Location
	Drop       Location
	DistanceKm float64
	Fare       float64
	CreatedAt  time.Time

	mu sync.Mutex
}

var validTransitions = map[RideStatus][]RideStatus{
	RideRequested: {RideOngoing, RideCancelled},
	RideOngoing:   {RideCompleted, RideCancelled},
}

func (r *Ride) transition(to RideStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range validTransitions[r.Status] {
		if s == to {
			r.Status = to
			return nil
		}
	}
	return ErrInvalidTransition
}

// haversine distance in km — say "euclidean on a grid" if simplifying.
func distKm(a, b Location) float64 {
	const R = 6371
	toRad := math.Pi / 180
	dLat := (b.Lat - a.Lat) * toRad
	dLng := (b.Lng - a.Lng) * toRad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(a.Lat*toRad)*math.Cos(b.Lat*toRad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * R * math.Asin(math.Sqrt(h))
}

// RideView is a lock-free snapshot of a ride for callers.
type RideView struct {
	ID         int
	RiderID    int
	DriverID   int
	Status     RideStatus
	Pickup     Location
	Drop       Location
	DistanceKm float64
	Fare       float64
	CreatedAt  time.Time
}

func (r *Ride) view() RideView {
	r.mu.Lock()
	defer r.mu.Unlock()
	return RideView{
		ID: r.ID, RiderID: r.RiderID, DriverID: r.DriverID, Status: r.Status,
		Pickup: r.Pickup, Drop: r.Drop, DistanceKm: r.DistanceKm,
		Fare: r.Fare, CreatedAt: r.CreatedAt,
	}
}
