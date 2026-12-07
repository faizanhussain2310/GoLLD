package main

import "errors"

var (
	ErrProductNotFound            = errors.New("product not found")
	ErrInsufficientFunds          = errors.New("insufficient funds")
	ErrProductOutOfStock          = errors.New("product out of stock")
	ErrInsufficientAmountReceived = errors.New("insufficient amount received")
	ErrChangeNotAvailable         = errors.New("change not available")
	ErrInvalidQuantity            = errors.New("invalid quantity")
)