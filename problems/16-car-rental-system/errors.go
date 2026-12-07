package main

import "errors"

var (
	ErrInvalidUserID         = errors.New("invalid user id")
	ErrInvalidCarID          = errors.New("invalid car id")
	ErrInvalidDriverID       = errors.New("invalid driver id")
	ErrInvalidPaymentMethod  = errors.New("invalid payment method")
	ErrCarReservationNotPossible = errors.New("car reservation not possible")
	ErrInvalidPrice          = errors.New("invalid rental price")
	ErrInvalidLicensePlate   = errors.New("invalid license plate")
	ErrReservationNotFound   = errors.New("reservation not found")
)
