package main

import "errors"

var (
	ErrNotEnoughFunds       = errors.New("not enough funds")
	ErrNoLockedFunds       = errors.New("no locked funds")
	ErrInvalidAccount      = errors.New("invalid account")
	ErrStockNotFound       = errors.New("stock not found")
	ErrStockAlreadyExists   = errors.New("stock already exists")
	ErrInsufficientHoldings = errors.New("insufficient holdings")
	ErrInvalidOrderType    = errors.New("invalid order type")
)
