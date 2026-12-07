package main

import "errors"

var (
	ErrOutOfBounds    = errors.New("position out of board bounds")
	ErrInvalidSnake   = errors.New("invalid snake: head must be above tail")
	ErrInvalidLadder  = errors.New("invalid ladder: bottom must be below top")
	ErrSamePosition   = errors.New("start and end cannot be the same cell")
	ErrCellOccupied   = errors.New("cell already has a snake head or ladder bottom")
)
