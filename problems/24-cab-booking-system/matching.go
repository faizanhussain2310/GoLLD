package main

import (
	"sync"
)

// FareCalculator is the strategy seam: normal, surged, night pricing
// swap in without touching the ride flow.
type FareCalculator interface {
	Calculate(distanceKm float64) float64
}

type StandardFare struct {
	Base  float64
	PerKm float64
}

func (f StandardFare) Calculate(distanceKm float64) float64 {
	return f.Base + f.PerKm*distanceKm
}

// SurgedFare wraps another calculator with a multiplier.
type SurgedFare struct {
	Inner      FareCalculator
	Multiplier float64
}

func (f SurgedFare) Calculate(distanceKm float64) float64 {
	return f.Inner.Calculate(distanceKm) * f.Multiplier
}

// MatchingService owns drivers. The registry lock guards the driver map only —
// never held during matching loops or ride logic. Double-assignment is
// prevented by the per-driver check-and-set in claim().
type MatchingService struct {
	mu      sync.RWMutex
	drivers map[int]*Driver
}

func NewMatchingService() *MatchingService {
	return &MatchingService{drivers: make(map[int]*Driver)}
}

func (s *MatchingService) RegisterDriver(name, cabType, plate string) *Driver {
	d := &Driver{ID: nextDriverID(), Name: name, Cab: Cab{ID: int(driverIDCounter.Load()), Type: cabType, Plate: plate}}
	s.mu.Lock()
	s.drivers[d.ID] = d
	s.mu.Unlock()
	return d
}

func (s *MatchingService) get(id int) (*Driver, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.drivers[id]
	if !ok {
		return nil, ErrDriverNotFound
	}
	return d, nil
}

func (s *MatchingService) SetOnline(id int) error {
	d, err := s.get(id)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Status == DriverOnRide {
		return ErrDriverBusy
	}
	d.Status = DriverAvailable
	return nil
}

func (s *MatchingService) SetOffline(id int) error {
	d, err := s.get(id)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Status == DriverOnRide {
		return ErrDriverBusy
	}
	d.Status = DriverOffline
	return nil
}

func (s *MatchingService) UpdateLocation(id int, loc Location) error {
	d, err := s.get(id)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.location = loc
	return nil
}

// findNearby returns available drivers within radius, nearest first.
// Naive scan = the honest baseline; say "geohash buckets or quadtree at scale".
func (s *MatchingService) findNearby(pickup Location, radiusKm float64) []*Driver {
	s.mu.RLock()
	snapshot := make([]*Driver, 0, len(s.drivers))
	for _, d := range s.drivers {
		snapshot = append(snapshot, d)
	}
	s.mu.RUnlock()

	type dd struct {
		d  *Driver
		km float64
	}
	var cands []dd
	for _, d := range snapshot {
		d.mu.Lock()
		status := d.Status
		loc := d.location
		d.mu.Unlock()
		if status != DriverAvailable {
			continue
		}
		if km := distKm(pickup, loc); km <= radiusKm {
			cands = append(cands, dd{d, km})
		}
	}
	// insertion sort by distance (tiny n)
	for i := 1; i < len(cands); i++ {
		for j := i; j > 0 && cands[j].km < cands[j-1].km; j-- {
			cands[j], cands[j-1] = cands[j-1], cands[j]
		}
	}
	out := make([]*Driver, len(cands))
	for i, c := range cands {
		out[i] = c.d
	}
	return out
}

// claim is the check-and-set: the ONLY place a driver goes AVAILABLE → ON_RIDE.
func (s *MatchingService) claim(d *Driver) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Status != DriverAvailable {
		return ErrDriverUnavailable
	}
	d.Status = DriverOnRide
	return nil
}

func (s *MatchingService) release(d *Driver) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Status = DriverAvailable
}
