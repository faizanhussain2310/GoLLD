package main

import (
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
)

// Slot represents a single parking space.
// Its metadata is immutable except for the occupancy status,
// which is managed by the Floor to avoid lock contention on individual slots.
type Slot struct {
	ID   string
	Type SlotType
}

// Floor manages a collection of slots.
// It owns a mutex to guard concurrent access to its slot pool.
type Floor struct {
	ID   string
	mu   sync.Mutex
	slots   map[string]*Slot           // all slots on this floor
	freeList map[SlotType][]string     // free slots by type for O(1) allocation
	occupied uint32                     // atomic counter for quick is-full check
}

// NewFloor creates a floor with a given set of slots.
func NewFloor(id string, slots []*Slot) *Floor {
	f := &Floor{
		ID:       id,
		slots:    make(map[string]*Slot, len(slots)),
		freeList: make(map[SlotType][]string),
	}
	for _, s := range slots {
		f.slots[s.ID] = s
		f.freeList[s.Type] = append(f.freeList[s.Type], s.ID)
	}
	return f
}

// FindAnyFree returns the first free slot matching one of the requested types.
func (f *Floor) FindAnyFree(types []SlotType) (*Slot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, t := range types {
		if len(f.freeList[t]) > 0 {
			id := f.freeList[t][0]
			f.freeList[t] = f.freeList[t][1:]
			atomic.AddUint32(&f.occupied, 1)
			return f.slots[id], nil
		}
	}
	return nil, ErrSlotNotFound
}

// Release returns a slot to the free list.
func (f *Floor) Release(slotID string, slotType SlotType) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, ok := f.slots[slotID]; !ok {
		return ErrSlotNotFound
	}
	f.freeList[slotType] = append(f.freeList[slotType], slotID)
	atomic.AddUint32(&f.occupied, ^uint32(0)) // decrement
	return nil
}

// OccupiedCount returns the number of occupied slots.
func (f *Floor) OccupiedCount() uint32 {
	return atomic.LoadUint32(&f.occupied)
}

// TotalSlots returns the total number of slots on this floor.
func (f *Floor) TotalSlots() int {
	return len(f.slots)
}

// AvailableByType returns a snapshot of available slots per type.
func (f *Floor) AvailableByType() map[SlotType]int {
	f.mu.Lock()
	defer f.mu.Unlock()

	avail := make(map[SlotType]int)
	for t, list := range f.freeList {
		avail[t] = len(list)
	}
	return avail
}

func generateSlotID() string {
	return fmt.Sprintf("S-%d", rand.Int())
}
