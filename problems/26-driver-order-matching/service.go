package main

import (
	"sort"
	"sync"
)

// MatchingService: rules + strategy injectable; locks: service RWMutex for
// maps, per-driver mutex for the claim. Never hold both across I/O.
type MatchingService struct {
	mu       sync.RWMutex
	drivers  map[int]*Driver
	orders   map[int]*Order
	pending  []*Order
	rules    allRules
	strategy MatchStrategy
}

func NewMatchingService(rules []MatchRule, strategy MatchStrategy) *MatchingService {
	return &MatchingService{
		drivers:  make(map[int]*Driver),
		orders:   make(map[int]*Order),
		rules:    rules,
		strategy: strategy,
	}
}

func (s *MatchingService) RegisterDriver(rating float64, loc Location) (*Driver, error) {
	if rating < 1.0 || rating > 5.0 {
		return nil, ErrInvalidRating
	}
	d := &Driver{ID: nextDriverID(), Rating: rating, Status: DriverAvailable, Location: loc}
	s.mu.Lock()
	s.drivers[d.ID] = d
	s.mu.Unlock()
	return d, nil
}

func (s *MatchingService) getDriver(id int) (*Driver, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.drivers[id]
	if !ok {
		return nil, ErrDriverNotFound
	}
	return d, nil
}

func (s *MatchingService) UpdateDriverLocation(id int, loc Location) error {
	d, err := s.getDriver(id)
	if err != nil {
		return err
	}
	d.mu.Lock()
	d.Location = loc
	d.mu.Unlock()
	return nil
}

// eligible returns rule-passing drivers under a map snapshot.
func (s *MatchingService) eligible(o *Order) []*Driver {
	s.mu.RLock()
	snapshot := make([]*Driver, 0, len(s.drivers))
	for _, d := range s.drivers {
		snapshot = append(snapshot, d)
	}
	s.mu.RUnlock()

	var out []*Driver
	for _, d := range snapshot {
		if s.rules.Eligible(d, o) {
			out = append(out, d)
		}
	}
	return out
}

// claim: atomic check-and-set AVAILABLE → ON_ORDER.
func claim(d *Driver) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Status != DriverAvailable {
		return ErrDriverUnavailable
	}
	d.Status = DriverOnOrder
	return nil
}

func (s *MatchingService) release(d *Driver) {
	d.mu.Lock()
	d.Status = DriverAvailable
	d.mu.Unlock()
}

// PlaceOrder: filter by rules → rank by strategy → claim best available;
// contention → next-best; nobody → PENDING queue.
func (s *MatchingService) PlaceOrder(isVIP bool, pickup, drop Location) (*Order, error) {
	o := &Order{ID: nextOrderID(), IsVIP: isVIP, Pickup: pickup, Drop: drop, Status: OrderPending}

	for _, d := range s.strategy.Rank(s.eligible(o), o) {
		if claim(d) == nil {
			o.Status, o.DriverID = OrderAssigned, d.ID
			s.mu.Lock()
			s.orders[o.ID] = o
			s.mu.Unlock()
			return o, nil
		}
	}
	s.mu.Lock()
	s.orders[o.ID] = o
	s.pending = append(s.pending, o)
	s.mu.Unlock()
	return o, ErrNoEligibleDriver
}

// CompleteOrder frees the driver and re-matches PENDING orders, VIP first.
func (s *MatchingService) CompleteOrder(orderID int) error {
	s.mu.RLock()
	o, ok := s.orders[orderID]
	s.mu.RUnlock()
	if !ok {
		return ErrOrderNotFound
	}
	if o.Status != OrderAssigned {
		return ErrInvalidTransition
	}
	o.Status = OrderCompleted

	if d, err := s.getDriver(o.DriverID); err == nil {
		s.release(d)
	}
	s.tryMatchPending()
	return nil
}

// tryMatchPending: VIP orders jump the queue.
func (s *MatchingService) tryMatchPending() {
	s.mu.Lock()
	sort.SliceStable(s.pending, func(i, j int) bool { return s.pending[i].IsVIP && !s.pending[j].IsVIP })
	queue := append([]*Order(nil), s.pending...)
	s.pending = nil
	s.mu.Unlock()

	for _, o := range queue {
		matched := false
		for _, d := range s.strategy.Rank(s.eligible(o), o) {
			if claim(d) == nil {
				o.Status, o.DriverID = OrderAssigned, d.ID
				matched = true
				break
			}
		}
		if !matched {
			s.mu.Lock()
			s.pending = append(s.pending, o) // re-queue unmatched (keeps VIP-first order)
			s.mu.Unlock()
		}
	}
}

func (s *MatchingService) GetOrder(id int) (*Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.orders[id]
	if !ok {
		return nil, ErrOrderNotFound
	}
	cp := *o
	return &cp, nil
}

func (s *MatchingService) PendingCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.pending)
}
