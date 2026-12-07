package main

import "errors"

var (
	ErrKeyNotFound     = errors.New("key not found")
	ErrKeyExpired      = errors.New("key expired")
	ErrInvalidCapacity = errors.New("capacity must be positive")
	ErrInvalidKey       = errors.New("invalid key")
)
