package main

import (
	"errors"
	"sync/atomic"
)

var (
	ErrNoSeats          = errors.New("no seats available")
	ErrTrainInvalid     = errors.New("invalid train or route")
	ErrBookingNotFound  = errors.New("booking not found")
	ErrAlreadyCancelled = errors.New("booking already cancelled")
)

var bookingIDCounter atomic.Int64

func nextBookingID() int { return int(bookingIDCounter.Add(1)) }

const (
	StatusConfirmed  = "CONFIRMED"
	StatusWaitlisted = "WAITLISTED"
	StatusCancelled  = "CANCELLED"
)

type Station struct {
	Code string
	Name string
}

// Train is a template (runs daily). Actual inventory is per (train, date).
type Train struct {
	Number  int
	Name    string
	Route   []Station // ordered; index = stop index
	Coaches []*Coach
}

func (t *Train) ServesRoute(from, to string) bool {
	fromIdx, toIdx := -1, -1
	for i, s := range t.Route {
		if s.Code == from {
			fromIdx = i
		}
		if s.Code == to {
			toIdx = i
		}
	}
	return fromIdx != -1 && toIdx != -1 && fromIdx < toIdx
}

type Coach struct {
	ID    string
	Type  string // SL, 3A, 2A, 1A
	Seats []*Seat
}

type Seat struct {
	Number int // seat number within coach
}

// Booking is per user journey. Seat info is only valid when status == CONFIRMED.
type Booking struct {
	ID        int
	UserID    int
	TrainNo   int
	Date      string // YYYY-MM-DD; the inventory dimension most candidates forget
	CoachType string
	Status    string
	CoachID   string
	SeatNo    int
}

// copy returns a detached snapshot so callers never share memory with the
// inventory's live booking. Call with the inventory lock held.
func (b *Booking) copy() *Booking {
	c := *b
	return &c
}
