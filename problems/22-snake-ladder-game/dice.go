package main

import "math/rand"

const (
	boardStart = 1
	boardEnd   = 100
)

// Dice is the seam for extensibility: a crooked/testable die is just another implementation.
type Dice interface {
	Roll() int
}

type NormalDice struct{}

func (NormalDice) Roll() int {
	return 1 + rand.Intn(6)
}
