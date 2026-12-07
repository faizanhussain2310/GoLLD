package main

import (
	"sync"
)

type ChangeDenomination int64

const (
	HundredRuppee ChangeDenomination = 100
	TwoHundredRuppee ChangeDenomination = 200
	FiveHundredRuppee ChangeDenomination = 500
)

var denominationInDecreasingOrder = []ChangeDenomination{FiveHundredRuppee, TwoHundredRuppee, HundredRuppee}

type CashDispenser struct {
	cash map[ChangeDenomination]int64
	mu   sync.Mutex
}

type Options func(*CashDispenser)

func NewCashDispenser(opts ...Options) *CashDispenser {
	cd := &CashDispenser{
		cash: make(map[ChangeDenomination]int64),
	}
	for _, opt := range opts {
		opt(cd)
	}
	return cd
}

func WithInitialCash(cash map[ChangeDenomination]int64) Options {
	return func(cd *CashDispenser) {
		cd.cash = cash
	}
}

func (c *CashDispenser) AddCash(denominations map[ChangeDenomination]int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for denom, count := range denominations {
		c.cash[denom] += count
	}
}

func (c *CashDispenser) DispenseCash(amount int64) (map[ChangeDenomination]int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	result := make(map[ChangeDenomination]int64)
	for _, denom := range denominationInDecreasingOrder {
		if amount <= 0 {
			break
		}
		minTaken := min(amount/int64(denom), c.cash[denom])
		result[denom] = minTaken
		amount -= minTaken * int64(denom)
	}

	if amount > 0 {
		return nil, ErrInsufficientChange
	}

	for denom, quantity := range result {
		c.cash[denom] -= quantity
	}

	return result, nil
}