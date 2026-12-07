package main

import (
	"sync"
)

type CabBookingSystem struct {
	mu      sync.RWMutex
	riders  map[int]*Rider
	rides   map[int]*Ride
	myRides map[int][]int // riderID -> ride IDs

	matching *MatchingService
	fare     FareCalculator
}

func NewCabBookingSystem(fare FareCalculator) *CabBookingSystem {
	return &CabBookingSystem{
		riders:   make(map[int]*Rider),
		rides:    make(map[int]*Ride),
		myRides:  make(map[int][]int),
		matching: NewMatchingService(),
		fare:     fare,
	}
}

func (cbs *CabBookingSystem) RegisterRider(name string) *Rider {
	r := &Rider{ID: nextRiderID(), Name: name}
	cbs.mu.Lock()
	cbs.riders[r.ID] = r
	cbs.mu.Unlock()
	return r
}

func (cbs *CabBookingSystem) Matching() *MatchingService { return cbs.matching }

const defaultRadiusKm = 5.0

// RequestRide: find nearby available drivers, claim nearest, start ride.
// Concurrency-safe: two riders racing for the same driver — claim() loses
// for one of them and we retry with the next-nearest.
func (cbs *CabBookingSystem) RequestRide(riderID int, pickup, drop Location) (*Ride, error) {
	cbs.mu.RLock()
	rider, ok := cbs.riders[riderID]
	cbs.mu.RUnlock()
	if !ok {
		return nil, ErrRiderNotFound
	}
	_ = rider

	for _, d := range cbs.matching.findNearby(pickup, defaultRadiusKm) {
		if err := cbs.matching.claim(d); err != nil {
			continue // someone else claimed this driver — try next
		}
		ride := &Ride{
			ID: nextRideID(), RiderID: riderID, DriverID: d.ID,
			Status: RideOngoing, Pickup: pickup, Drop: drop,
			DistanceKm: distKm(pickup, drop),
		}
		cbs.mu.Lock()
		cbs.rides[ride.ID] = ride
		cbs.myRides[riderID] = append(cbs.myRides[riderID], ride.ID)
		cbs.mu.Unlock()
		return ride, nil
	}
	return nil, ErrNoDriversNearby
}

func (cbs *CabBookingSystem) CompleteRide(rideID int) (*RideView, error) {
	cbs.mu.RLock()
	ride, ok := cbs.rides[rideID]
	cbs.mu.RUnlock()
	if !ok {
		return nil, ErrRideNotFound
	}
	if err := ride.transition(RideCompleted); err != nil {
		return nil, err
	}
	ride.mu.Lock()
	ride.Fare = cbs.fare.Calculate(ride.DistanceKm)
	ride.mu.Unlock()

	d, err := cbs.matching.get(ride.DriverID)
	if err != nil {
		return nil, err
	}
	cbs.matching.release(d)

	v := ride.view()
	return &v, nil
}

func (cbs *CabBookingSystem) CancelRide(rideID int) error {
	cbs.mu.RLock()
	ride, ok := cbs.rides[rideID]
	cbs.mu.RUnlock()
	if !ok {
		return ErrRideNotFound
	}
	if err := ride.transition(RideCancelled); err != nil {
		return err
	}
	if d, err := cbs.matching.get(ride.DriverID); err == nil {
		cbs.matching.release(d)
	}
	return nil
}

func (cbs *CabBookingSystem) RideHistory(riderID int) []RideView {
	cbs.mu.RLock()
	var ids []int
	ids = append(ids, cbs.myRides[riderID]...)
	cbs.mu.RUnlock()

	out := make([]RideView, 0, len(ids))
	for _, id := range ids {
		cbs.mu.RLock()
		r, ok := cbs.rides[id]
		cbs.mu.RUnlock()
		if !ok {
			continue
		}
		out = append(out, r.view())
	}
	return out
}
