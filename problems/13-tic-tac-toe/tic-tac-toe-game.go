package main

import "sync"

type TicTacToeGame interface {
	CreateUser(name string) (id int64)
	CreateGame(player1, player2 int64) (error)
	PerformMove(playerId, row, col int64, symbol Symbol) (bool, bool, error)
	GetGameState() ([3][3]Symbol)
}

var _ TicTacToeGame = (*TicTacToe)(nil)

type TicTacToe struct {
	grid *Grid
	playerManager *PlayerManager
	gameState GameState
	mu sync.Mutex
}

func NewTicTacToe() *TicTacToe {
	return &TicTacToe{
		grid: NewGrid(),
		playerManager: NewPlayerManager(),
		gameState: &CrossState{},
	}
}

func (t *TicTacToe) CreateUser(name string) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	player := t.playerManager.AddPlayer(name)
	return player
}

func (t *TicTacToe) CreateGame(player1, player2 int64) (error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	player1Data, err1 := t.playerManager.GetPlayer(player1)
	player2Data, err2 := t.playerManager.GetPlayer(player2)
	if err1 != nil || err2 != nil {
		return ErrPlayerNotFound
	}

	if err := t.grid.AddPlayerToGame(player1Data); err != nil {
		return err
	}
	if err := t.grid.AddPlayerToGame(player2Data); err != nil {
		return err
	}
	return nil
}

// boolean indicating if the game has been won after this move and error if any
func (t *TicTacToe) PerformMove(playerId, row, col int64, symbol Symbol) (bool, bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.gameState.GetStateSymbol() != symbol {
		return false, false, ErrInvalidSymbolForPlayer
	}

	err := t.grid.AddSymbol(playerId, row, col, symbol)
	if err != nil {
		return false, t.grid.IsGameOver(), err
	}

	t.gameState = t.gameState.NextState()

	didWin := t.grid.IsGameWon()
	isTerminal := didWin || t.grid.IsGameOver()
	return didWin, isTerminal, nil
}

func (t *TicTacToe) GetGameState() ([3][3]Symbol) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.grid.GetCurrentStateOfGame()
}