package main

import "sync"

type Grid struct {
	cells [3][3]Symbol
	players map[int64]*Player
	lastPlayer int64
	mu sync.RWMutex
}

func NewGrid() *Grid {
	return &Grid{
		players: make(map[int64]*Player),
		lastPlayer: -1,
	}
}

func (g *Grid) AddPlayerToGame(player *Player) (error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if len(g.players) >= 2 {
		return ErrGameFull
	}

	g.players[player.id] = player
	return nil
}

func (g *Grid) GetPlayer(playerID int64) (*Player, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	player, ok := g.players[playerID]
	if !ok {
		return nil, ErrPlayerNotFound
	}
	return player, nil
}

func (g *Grid) AddSymbol(playerID int64, row, col int64, symbol Symbol) (error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.players[playerID]; !ok {
		return ErrPlayerNotFound
	}

	if g.IsGameWon() || g.IsGameOver() {
		return ErrGameOver
	}

	if g.cells[row][col] != Empty {
		return ErrCellOccupied
	}

	if g.lastPlayer != -1 && g.lastPlayer == playerID {
		return ErrInvalidPlayer
	}

	g.cells[row][col] = symbol
	g.lastPlayer = playerID
	return nil
}

func (g *Grid) IsGameWon() bool {
	// Checking Rows
	for row := range 3 {
		symbolX, symbolO := 0, 0
		for col := range 3 {
			if g.cells[row][col] == X {
				symbolX++
			} else if g.cells[row][col] == O {
				symbolO++
			}
		}
		if symbolX == 3 || symbolO == 3 {
			return true
		}
	}

	// Checking Columns
	for col := range 3 {
		symbolX, symbolO := 0, 0
		for row := range 3 {
			if g.cells[row][col] == X {
				symbolX++
			} else if g.cells[row][col] == O {
				symbolO++
			}
		}
		if symbolX == 3 || symbolO == 3 {
			return true
		}
	}

	// Checking Diagonals
	symbolX, symbolO := 0, 0
	for i := range 3 {
		if g.cells[i][i] == X {
			symbolX++
		} else if g.cells[i][i] == O {
			symbolO++
		}
	}
	if symbolX == 3 || symbolO == 3 {
		return true
	}

	symbolX, symbolO = 0, 0
	for i := range 3 {
		if g.cells[i][2-i] == X {
			symbolX++
		} else if g.cells[i][2-i] == O {
			symbolO++
		}
	}
	if symbolX == 3 || symbolO == 3 {
		return true
	}

	return false
}

func (g *Grid) IsGameOver() bool {
	count := 0
	for row := range 3 {
		for col := range 3 {
			if g.cells[row][col] != Empty {
				count++
			}
		}
	}
	return count == 9
}

func (g *Grid) GetCurrentStateOfGame() [3][3]Symbol {
	return g.cells
}