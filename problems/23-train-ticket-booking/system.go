package main

import "sync"

type invKey struct {
	TrainNo int
	Date    string
}

type bookingRef struct {
	b   *Booking
	inv *Inventory
}

// BookingSystem is the coordinator. Its own lock only guards the maps;
// seat contention is handled by each Inventory's lock (never held together).
type BookingSystem struct {
	mu          sync.Mutex
	trains      map[int]*Train
	inventories map[invKey]*Inventory
	bookings    map[int]*bookingRef
}

func NewBookingSystem() *BookingSystem {
	return &BookingSystem{
		trains:      make(map[int]*Train),
		inventories: make(map[invKey]*Inventory),
		bookings:    make(map[int]*bookingRef),
	}
}

func (s *BookingSystem) AddTrain(t *Train) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.trains[t.Number] = t
}

func (s *BookingSystem) SearchTrains(from, to string) []*Train {
	s.mu.Lock()
	defer s.mu.Unlock()
	var res []*Train
	for _, t := range s.trains {
		if t.ServesRoute(from, to) {
			res = append(res, t)
		}
	}
	return res
}

// inventoryFor lazily creates the (train, date) inventory.
func (s *BookingSystem) inventoryFor(trainNo int, date string) (*Inventory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.trains[trainNo]
	if !ok {
		return nil, ErrTrainInvalid
	}
	k := invKey{trainNo, date}
	inv, ok := s.inventories[k]
	if !ok {
		inv = NewInventory(t.Coaches)
		s.inventories[k] = inv
	}
	return inv, nil
}

func (s *BookingSystem) Availability(trainNo int, date, coachType string) (int, error) {
	inv, err := s.inventoryFor(trainNo, date)
	if err != nil {
		return 0, err
	}
	return inv.Available(coachType), nil
}

func (s *BookingSystem) BookTicket(userID, trainNo int, date, coachType string) (*Booking, error) {
	inv, err := s.inventoryFor(trainNo, date)
	if err != nil {
		return nil, err
	}
	b := &Booking{ID: nextBookingID(), UserID: userID, TrainNo: trainNo, Date: date, CoachType: coachType}
	s.mu.Lock()
	s.bookings[b.ID] = &bookingRef{b, inv}
	s.mu.Unlock()
	return inv.Book(b), nil
}

func (s *BookingSystem) lookup(id int) (*bookingRef, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ref, ok := s.bookings[id]
	if !ok {
		return nil, ErrBookingNotFound
	}
	return ref, nil
}

func (s *BookingSystem) CancelTicket(id int) error {
	ref, err := s.lookup(id)
	if err != nil {
		return err
	}
	_, err = ref.inv.Cancel(ref.b)
	return err
}

func (s *BookingSystem) GetBooking(id int) (*Booking, error) {
	ref, err := s.lookup(id)
	if err != nil {
		return nil, err
	}
	return ref.inv.Snapshot(ref.b), nil
}
