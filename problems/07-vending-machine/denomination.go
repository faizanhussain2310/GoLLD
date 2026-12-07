package main

import "sync"

// Denominations represents Indian currency values.
type Denominations int64

const (
	OneRupee         Denominations = 1
	TwoRupee         Denominations = 2
	FiveRupee        Denominations = 5
	TenRupee         Denominations = 10
	TwentyRupee      Denominations = 20
	FiftyRupee       Denominations = 50
	HundredRupee     Denominations = 100
	TwoHundredRupee  Denominations = 200
	FiveHundredRupee Denominations = 500
)

// Descending order for greedy change calculation.
var descendingDenominations = []Denominations{
	FiveHundredRupee,
	TwoHundredRupee,
	HundredRupee,
	FiftyRupee,
	TwentyRupee,
	TenRupee,
	FiveRupee,
	TwoRupee,
	OneRupee,
}

// DenominationManager tracks available change.
type DenominationManager struct {
	change map[Denominations]int64
	mu     sync.Mutex
}

type DenominationOption func(*DenominationManager)

func NewDenominationManager(opts ...DenominationOption) *DenominationManager {
	dm := &DenominationManager{
		change: make(map[Denominations]int64),
	}
	for _, opt := range opts {
		opt(dm)
	}
	return dm
}

// WithInitialChange is a single functional option that accepts all denominations.
// Replaces 8 separate functions (AddOneRupeeChange, AddTwoRupeeChange, etc.)
func WithInitialChange(initial map[Denominations]int64) DenominationOption {
	return func(dm *DenominationManager) {
		for denom, qty := range initial {
			dm.change[denom] = qty
		}
	}
}

// AddChange increases the quantity of a denomination.
func (dm *DenominationManager) AddChange(denom Denominations, qty int64) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.change[denom] += qty
}

// GetQuantity returns how many notes/coins of a denomination are available.
func (dm *DenominationManager) GetQuantity(denom Denominations) int64 {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	return dm.change[denom]
}

// CanMakeChange checks if exact change can be given without modifying state.
// PURE FUNCTION: no side effects, reads only.
func (dm *DenominationManager) CanMakeChange(amount int64) bool {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	remaining := amount
	for _, denom := range descendingDenominations {
		if remaining <= 0 {
			break
		}
		available := dm.change[denom]
		if available == 0 {
			continue
		}
		needed := remaining / int64(denom)
		if needed > available {
			needed = available
		}
		remaining -= needed * int64(denom)
	}
	return remaining == 0
}

// DeductChange removes the exact denominations needed for the amount.
// Returns error if exact change cannot be made.
func (dm *DenominationManager) DeductChange(amount int64) (map[Denominations]int64, error) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	result := make(map[Denominations]int64)
	remaining := amount

	for _, denom := range descendingDenominations {
		if remaining <= 0 {
			break
		}
		available := dm.change[denom]
		if available == 0 {
			continue
		}
		needed := remaining / int64(denom)
		if needed > available {
			needed = available
		}
		if needed > 0 {
			result[denom] = needed
			remaining -= needed * int64(denom)
		}
	}

	if remaining > 0 {
		return nil, ErrChangeNotAvailable
	}

	// Apply deductions only after confirming we can make exact change
	for denom, qty := range result {
		dm.change[denom] -= qty
	}

	return result, nil
}

// GetSnapshot returns a copy of available change.
func (dm *DenominationManager) GetSnapshot() map[Denominations]int64 {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	copy := make(map[Denominations]int64, len(dm.change))
	for k, v := range dm.change {
		copy[k] = v
	}
	return copy
}
