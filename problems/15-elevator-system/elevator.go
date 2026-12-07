package main

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

// ── ID counter ────────────────────────────────────────────────────────────────

var idCounter int64

// ── Direction ─────────────────────────────────────────────────────────────────

type Direction string

const (
	Up   Direction = "UP"
	Down Direction = "DOWN"
	Idle Direction = "IDLE"
)

// ── Request ───────────────────────────────────────────────────────────────────

type Request struct {
	sourceFloor      int
	destinationFloor int
}

// ── Elevator ──────────────────────────────────────────────────────────────────

type Elevator struct {
	id           int64
	capacity     int          // max concurrent requests queued
	currentFloor int
	direction    Direction
	requests     chan *Request // buffered: acts as the pending work queue
	mu           sync.RWMutex
}

func CreateElevator(capacity int) *Elevator {
	id := atomic.AddInt64(&idCounter, 1)
	e := &Elevator{
		id:           id,
		capacity:     capacity,
		currentFloor: 1,
		direction:    Idle,
		requests:     make(chan *Request, capacity),
	}
	go e.run() // one goroutine per elevator, processes requests in order
	return e
}

// AddRequest enqueues a request. Returns false if the elevator queue is full.
func (e *Elevator) AddRequest(req *Request) bool {
	select {
	case e.requests <- req:
		return true
	default:
		return false // queue full
	}
}

// GetCurrentFloor is safe to call from any goroutine.
func (e *Elevator) GetCurrentFloor() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.currentFloor
}

// GetDirection is safe to call from any goroutine.
func (e *Elevator) GetDirection() Direction {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.direction
}

// run is the elevator's dispatch goroutine. Processes one request at a time.
func (e *Elevator) run() {
	for req := range e.requests {
		e.processRequest(req)
	}
}

// processRequest moves elevator to sourceFloor (pick up), then to destination.
func (e *Elevator) processRequest(req *Request) {
	e.moveToFloor(req.sourceFloor)
	fmt.Printf("[Elevator %d] Picked up passenger at floor %d\n", e.id, req.sourceFloor)
	e.moveToFloor(req.destinationFloor)
	fmt.Printf("[Elevator %d] Dropped off passenger at floor %d\n", e.id, req.destinationFloor)

	e.mu.Lock()
	e.direction = Idle
	e.mu.Unlock()
}

// moveToFloor simulates floor-by-floor travel with a sleep per floor.
func (e *Elevator) moveToFloor(target int) {
	current := e.GetCurrentFloor()
	if current == target {
		return
	}

	if current < target {
		e.mu.Lock()
		e.direction = Up
		e.mu.Unlock()
		for floor := current + 1; floor <= target; floor++ {
			time.Sleep(300 * time.Millisecond) // simulate travel time
			e.mu.Lock()
			e.currentFloor = floor
			e.mu.Unlock()
			fmt.Printf("[Elevator %d] ↑ floor %d\n", e.id, floor)
		}
	} else {
		e.mu.Lock()
		e.direction = Down
		e.mu.Unlock()
		for floor := current - 1; floor >= target; floor-- {
			time.Sleep(300 * time.Millisecond)
			e.mu.Lock()
			e.currentFloor = floor
			e.mu.Unlock()
			fmt.Printf("[Elevator %d] ↓ floor %d\n", e.id, floor)
		}
	}
}

// ── ElevatorStatus (snapshot returned to caller) ──────────────────────────────

type ElevatorStatus struct {
	ID           int64
	CurrentFloor int
	Direction    Direction
	Capacity     int
}

func (e *Elevator) GetStatus() ElevatorStatus {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return ElevatorStatus{
		ID:           e.id,
		CurrentFloor: e.currentFloor,
		Direction:    e.direction,
		Capacity:     e.capacity,
	}
}

// ── ElevatorManager ───────────────────────────────────────────────────────────

type ElevatorManager struct {
	elevators map[int64]*Elevator
	mu        sync.Mutex
}

func CreateElevatorManager() *ElevatorManager {
	return &ElevatorManager{
		elevators: make(map[int64]*Elevator),
	}
}

func (m *ElevatorManager) AddElevator(capacity int) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := CreateElevator(capacity)
	m.elevators[e.id] = e
	return e.id
}

// RequestElevator finds the nearest elevator and queues the request on it.
func (m *ElevatorManager) RequestElevator(sourceFloor, destinationFloor int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.elevators) == 0 {
		return ErrNoElevatorsAvailable
	}

	best := m.findBestElevator(sourceFloor)
	if best == nil {
		return ErrNoElevatorsAvailable
	}

	req := &Request{sourceFloor: sourceFloor, destinationFloor: destinationFloor}
	if !best.AddRequest(req) {
		return ErrElevatorQueueFull
	}

	fmt.Printf("[System] Request floor %d→%d assigned to elevator %d\n",
		sourceFloor, destinationFloor, best.id)
	return nil
}

// findBestElevator picks the elevator closest to sourceFloor.
// Caller must hold m.mu.
func (m *ElevatorManager) findBestElevator(sourceFloor int) *Elevator {
	var best *Elevator
	bestDist := math.MaxInt32

	for _, e := range m.elevators {
		dist := int(math.Abs(float64(e.GetCurrentFloor() - sourceFloor)))
		if dist < bestDist {
			bestDist = dist
			best = e
		}
	}
	return best
}

func (m *ElevatorManager) GetElevatorStatus(id int64) (ElevatorStatus, error) {
	m.mu.Lock()
	e, ok := m.elevators[id]
	m.mu.Unlock() // unlock before calling GetStatus — no nested locking

	if !ok {
		return ElevatorStatus{}, ErrElevatorNotFound
	}
	return e.GetStatus(), nil
}
