package main

import "sync"

type seatKey struct {
	CoachID   string
	CoachType string
	SeatNo    int
}

// Inventory is the seat state for ONE (train, date) pair.
// Lock granularity: per (train, date). Seats AND waitlist share the same
// mutex so cancel + waitlist promotion is one atomic step.
type Inventory struct {
	mu        sync.Mutex
	seatOrder []seatKey // deterministic allocation order
	occupied  map[seatKey]*Booking
	waitlist  []*Booking // FIFO
}

func NewInventory(coaches []*Coach) *Inventory {
	inv := &Inventory{occupied: make(map[seatKey]*Booking)}
	for _, c := range coaches {
		for _, s := range c.Seats {
			inv.seatOrder = append(inv.seatOrder, seatKey{c.ID, c.Type, s.Number})
		}
	}
	return inv
}

// findFree must be called with mu held.
func (inv *Inventory) findFree(coachType string) (seatKey, bool) {
	for _, k := range inv.seatOrder {
		if k.CoachType == coachType && inv.occupied[k] == nil {
			return k, true
		}
	}
	return seatKey{}, false
}

func (inv *Inventory) assign(b *Booking, k seatKey) {
	inv.occupied[k] = b
	b.Status, b.CoachID, b.SeatNo = StatusConfirmed, k.CoachID, k.SeatNo
}

// Book: find + occupy (or waitlist) in one critical section.
func (inv *Inventory) Book(b *Booking) *Booking {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	if k, ok := inv.findFree(b.CoachType); ok {
		inv.assign(b, k)
	} else {
		b.Status = StatusWaitlisted
		inv.waitlist = append(inv.waitlist, b)
	}
	return b.copy()
}

// Cancel frees the seat and promotes the first waitlisted booking of the
// same coach type, all under one lock.
func (inv *Inventory) Cancel(b *Booking) (*Booking, error) {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	switch b.Status {
	case StatusCancelled:
		return b.copy(), ErrAlreadyCancelled
	case StatusWaitlisted:
		for i, w := range inv.waitlist {
			if w == b {
				inv.waitlist = append(inv.waitlist[:i], inv.waitlist[i+1:]...)
				break
			}
		}
	case StatusConfirmed:
		k := seatKey{b.CoachID, b.CoachType, b.SeatNo}
		delete(inv.occupied, k)
		inv.promote(k)
	}
	b.Status = StatusCancelled
	return b.copy(), nil
}

// promote gives the freed seat to the first waitlisted booking of its type.
func (inv *Inventory) promote(k seatKey) {
	for i, w := range inv.waitlist {
		if w.CoachType == k.CoachType {
			inv.waitlist = append(inv.waitlist[:i], inv.waitlist[i+1:]...)
			inv.assign(w, k)
			return
		}
	}
}

func (inv *Inventory) Snapshot(b *Booking) *Booking {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return b.copy()
}

func (inv *Inventory) Available(coachType string) int {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	n := 0
	for _, k := range inv.seatOrder {
		if k.CoachType == coachType && inv.occupied[k] == nil {
			n++
		}
	}
	return n
}
