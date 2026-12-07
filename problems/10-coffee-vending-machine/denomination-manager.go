package main

type DenominationManager struct {
	denomination map[Denomination]int64
}

type Options func(dm *DenominationManager)

func NewDenominationManager(opts ...Options) *DenominationManager {
	dm := &DenominationManager{
		denomination: make(map[Denomination]int64),
	}
	for _, opt := range opts {
		opt(dm)
	}
	return dm
}

func WithInitialDenominations(denom map[Denomination]int64) Options {
	return func(dm *DenominationManager) {
		for d, v := range denom {
			dm.denomination[d] = v
		}
	}
}

func (dm *DenominationManager) AddDenomination(d Denomination, count int64) {
	dm.denomination[d] += count
}

func (dm *DenominationManager) RemoveDenomination(d Denomination, count int64) {
	dm.denomination[d] -= count
	if dm.denomination[d] < 0 {
		dm.denomination[d] = 0
	}
}

// Using Greedy Algorithm
func (dm *DenominationManager) CheckForPayment(amount int64) (map[Denomination]int64, bool) {
	denominationToBeDeduct := make(map[Denomination]int64)
	for _, denom := range denominationInDecreaseingOrder {
		if amount <= 0 {
			break
		}
		count := dm.denomination[denom]
		if count == 0 {
			continue
		}
		maxTaken := amount / int64(denom)
		denomTaken := min(maxTaken, count)
		denominationToBeDeduct[denom] = denomTaken
		amount -= denomTaken * int64(denom)
	}
	if amount > 0 {
		return nil, false
	}
	return denominationToBeDeduct, true
}

