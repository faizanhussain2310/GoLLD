package main

import "errors"

var (
	ErrInvalidMove = errors.New("invalid move")
	ErrGameOver    = errors.New("game over")
	ErrPlayerNotFound = errors.New("player not found")
	ErrInvalidPlayer = errors.New("invalid player")
	ErrGameFull     = errors.New("game full, cannot add more players")
	ErrCellOccupied = errors.New("cell occupied")
	ErrInvalidSymbolForPlayer = errors.New("invalid symbol for player")
)
