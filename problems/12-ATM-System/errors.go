package main

import "errors"

var (
	ErrAccountNotFound        = errors.New("account not found")
	ErrInsufficientFunds      = errors.New("insufficient funds")
	ErrDebitCardAlreadyIssued = errors.New("debit card already issued")
	ErrDebitCardNotFound      = errors.New("debit card not found")
	ErrInvalidPin             = errors.New("invalid pin")
	ErrPinNotSet              = errors.New("pin not set — call CreatePin first")
	ErrInsufficientChange     = errors.New("insufficient change in ATM")
)
