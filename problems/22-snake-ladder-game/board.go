package main

import "fmt"

// Jump represents a snake (from > to) or a ladder (from < to) on the board.
// One map, one lookup — no separate snake/ladder types needed.
type Jump struct {
	From int
	To   int
}

// Board owns all placement rules. Position model is linear 1..100
// (row/col is derivable and only needed for display, not gameplay).
type Board struct {
	jumps map[int]Jump // key: starting cell
}

func NewBoard() *Board {
	return &Board{jumps: make(map[int]Jump)}
}

func (b *Board) AddSnake(from, to int) error {
	if !b.inBounds(from) || !b.inBounds(to) {
		return ErrOutOfBounds
	}
	if from <= to {
		return ErrInvalidSnake
	}
	return b.addJump(Jump{From: from, To: to})
}

func (b *Board) AddLadder(from, to int) error {
	if !b.inBounds(from) || !b.inBounds(to) {
		return ErrOutOfBounds
	}
	if from >= to {
		return ErrInvalidLadder
	}
	return b.addJump(Jump{From: from, To: to})
}

func (b *Board) addJump(j Jump) error {
	if _, exists := b.jumps[j.From]; exists {
		return ErrCellOccupied
	}
	b.jumps[j.From] = j
	return nil
}

func (b *Board) inBounds(pos int) bool {
	return pos >= boardStart && pos <= boardEnd
}

// Resolve applies the snake/ladder at pos if any, logging which was hit.
// Direction tells us which: To > pos means ladder, To < pos means snake.
func (b *Board) Resolve(pos int) int {
	jump, ok := b.jumps[pos]
	if !ok {
		return pos
	}
	kind := "SNAKE 🐍"
	if jump.To > pos {
		kind = "LADDER 🪜"
	}
	fmt.Printf("  %s! %d -> %d\n", kind, pos, jump.To)
	return jump.To
}

// IsWinning checks whether pos is the finish line.
func (b *Board) IsWinning(pos int) bool {
	return pos == boardEnd
}
