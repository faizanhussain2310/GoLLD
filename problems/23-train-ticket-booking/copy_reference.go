package main

import (
	"maps"
	"slices"
)

// REFERENCE ONLY: not used by the booking flow. Kept compiling so it can't rot.
// Shows how to deep-copy a struct that has reference-type fields.
// Booking.copy() (types.go) is shallow, which is safe only while Booking
// holds ints and strings. The moment a slice, map or pointer is added,
// copy it here the same way, or snapshots will share memory with live state.

type refPassenger struct {
	Name string
	Age  int
}

type refBooking struct {
	ID         int
	Passengers []refPassenger    // slice: header copy shares the backing array
	Meta       map[string]string // map: copy shares the same map
	Primary    *refPassenger     // pointer: copy shares the pointee
}

func (b *refBooking) deepCopy() *refBooking {
	c := *b // copies value fields, plus slice header / map ref / pointer (still shared)

	c.Passengers = slices.Clone(b.Passengers) // new backing array (Go 1.21+)
	// pre-1.21 equivalent:
	//   c.Passengers = make([]refPassenger, len(b.Passengers))
	//   copy(c.Passengers, b.Passengers)

	c.Meta = maps.Clone(b.Meta) // new map (Go 1.21+)

	if b.Primary != nil { // new pointee
		p := *b.Primary
		c.Primary = &p
	}

	// NOTE: Clone/copy are one level deep. If refPassenger itself held a
	// slice/map/pointer, loop over c.Passengers and deep-copy each element.
	return &c
}
