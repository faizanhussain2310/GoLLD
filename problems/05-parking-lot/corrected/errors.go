package main

import "errors"

var (
	ErrLotFull          = errors.New("parking lot is full")
	ErrTicketInvalid    = errors.New("ticket is invalid or already used")
	ErrSlotNotFound     = errors.New("slot not found")
	ErrAlreadyParked    = errors.New("vehicle is already parked")
)
