package main

import "errors"

var (
	ErrItemNotFound = errors.New("item not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidQuantity = errors.New("invalid quantity")
	ErrCoffeeTypeNotFound = errors.New("coffee type not found")
	ErrCoffeeItemAlreadyExists = errors.New("coffee item already exists")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInsufficientChange = errors.New("insufficient change")
)
