package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// ParkingLot is the public interface for the system.
type ParkingLot struct {
	mu           sync.RWMutex
	Name         string
	Floors       []*Floor
	ticketStore  map[string]Ticket   // ticketID -> Ticket
	activePlates map[string]struct{} // license plate -> exists (prevent double-park)
	pricing      PricingStrategy
	allocator    AllocationStrategy
}

// NewParkingLot creates a parking lot with functional options.
func NewParkingLot(name string, opts ...Option) *ParkingLot {
	pl := &ParkingLot{
		Name:         name,
		ticketStore:  make(map[string]Ticket),
		activePlates: make(map[string]struct{}),
		pricing:      &HourlyRate{Rate: 2.0}, // default
		allocator:    &FirstAvailable{},
	}
	for _, opt := range opts {
		opt(pl)
	}
	return pl
}

// Option configures a ParkingLot.
type Option func(*ParkingLot)

func WithFloors(floors []*Floor) Option {
	return func(pl *ParkingLot) { 		pl.Floors = floors }
}

func WithPricing(p PricingStrategy) Option {
	return func(pl *ParkingLot) { pl.pricing = p }
}

func WithStrategy(a AllocationStrategy) Option {
	return func(pl *ParkingLot) { pl.allocator = a }
}

// Park handles vehicle entry. Thread-safe.
func (pl *ParkingLot) Park(v Vehicle) (*Ticket, error) {
	pl.mu.Lock()
	defer pl.mu.Unlock()

	// Prevent double-parking
	if _, exists := pl.activePlates[v.LicensePlate]; exists {
		return nil, ErrAlreadyParked
	}

	// Find a slot using the allocation strategy
	slot, err := pl.allocator.FindSlot(pl, v)
	if err != nil {
		return nil, err
	}

	ticket := Ticket{
		ID:        generateTicketID(),
		Vehicle:   v,
		SlotID:    slot.ID,
		EnteredAt: time.Now(),
	}
	pl.ticketStore[ticket.ID] = ticket
	pl.activePlates[v.LicensePlate] = struct{}{}
	return &ticket, nil
}

// Leave handles vehicle exit. Thread-safe.
func (pl *ParkingLot) Leave(ticketID string) (*Receipt, error) {
	pl.mu.Lock()
	defer pl.mu.Unlock()

	ticket, ok := pl.ticketStore[ticketID]
	if !ok {
		return nil, ErrTicketInvalid
	}

	// Clean up
	delete(pl.ticketStore, ticketID)
	delete(pl.activePlates, ticket.Vehicle.LicensePlate)

	// Free the slot (must match the correct floor)
	for _, floor := range pl.Floors {
		if err := floor.Release(ticket.SlotID, slotTypeForVehicle(ticket.Vehicle)); err == nil {
			break
		}
	}

	exitTime := time.Now()
	amount := pl.pricing.Calculate(ticket.EnteredAt, exitTime)

	receipt := &Receipt{
		TicketID:  ticket.ID,
		EnteredAt: ticket.EnteredAt,
		ExitedAt:  exitTime,
		Duration:  exitTime.Sub(ticket.EnteredAt),
		Amount:    amount,
	}
	return receipt, nil
}

// Availability returns remaining slots per type across all floors.
func (pl *ParkingLot) Availability() map[SlotType]int {
	pl.mu.RLock()
	defer pl.mu.RUnlock()

	total := make(map[SlotType]int)
	for _, floor := range pl.Floors {
		for t, count := range floor.AvailableByType() {
			total[t] += count
		}
	}
	return total
}

// Close is a no-op here but part of the expected interface.
func (pl *ParkingLot) Close() error {
	return nil
}

func generateTicketID() string {
	return fmt.Sprintf("T-%d", rand.Int())
}

func slotTypeForVehicle(v Vehicle) SlotType {
	if v.Type == Motorcycle {
		return MotorcycleSlot
	}
	if v.IsEV {
		return EVSlot
	}
	if v.IsHandicapped {
		return HandicappedSlot
	}
	if v.Type == Truck {
		return LargeSlot
	}
	return CompactSlot
}
