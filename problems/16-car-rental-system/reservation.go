package main

import "sync"

type ReservationManager struct {
	reservations map[int64]*Reservation
	mu           sync.RWMutex
}

func NewReservationManager() *ReservationManager {
	return &ReservationManager{
		reservations: make(map[int64]*Reservation),
	}
}

func (rm *ReservationManager) Add(r *Reservation) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.reservations[r.id] = r
}

func (rm *ReservationManager) Get(id int64) (*Reservation, bool) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	r, ok := rm.reservations[id]
	return r, ok
}

func (rm *ReservationManager) Delete(id int64) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if _, ok := rm.reservations[id]; !ok {
		return ErrReservationNotFound
	}
	delete(rm.reservations, id)
	return nil
}
