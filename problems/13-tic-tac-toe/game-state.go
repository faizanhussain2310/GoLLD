package main

type Symbol string

const (
	Empty  Symbol = ""
	X      Symbol = "X"
	O      Symbol = "O"
)

// State Pattern
type GameState interface {
	GetStateSymbol() Symbol
	NextState() GameState
}

type CrossState struct {}

func (s *CrossState) GetStateSymbol() Symbol {
	return X
}

func (s *CrossState) NextState() GameState {
	return &OState{}
}

type OState struct {}

func (s *OState) GetStateSymbol() Symbol {
	return O
}

func (s *OState) NextState() GameState {
	return &CrossState{}
}

