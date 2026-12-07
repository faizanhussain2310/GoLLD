package main

import (
	"errors"
	"fmt"
)

func printBoard(game TicTacToeGame) {
	state := game.GetGameState()
	fmt.Println("  0   1   2")
	for i, row := range state {
		fmt.Printf("%d ", i)
		for j, cell := range row {
			if cell == Empty {
				fmt.Print(".")
			} else {
				fmt.Print(string(cell))
			}
			if j < 2 {
				fmt.Print(" | ")
			}
		}
		fmt.Println()
		if i < 2 {
			fmt.Println("  ---------")
		}
	}
	fmt.Println()
}

func move(game TicTacToeGame, playerID, row, col int64, sym Symbol, label string) (bool, bool) {
	won, terminal, err := game.PerformMove(playerID, row, col, sym)
	if err != nil {
		fmt.Printf("  [%s] move (%d,%d) sym=%s → ERR: %v\n", label, row, col, sym, err)
		return won, terminal
	}
	fmt.Printf("  [%s] move (%d,%d) sym=%s → won=%v terminal=%v\n", label, row, col, sym, won, terminal)
	return won, terminal
}

func main() {
	fmt.Println("==============================================")
	fmt.Println("Scenario 1: X wins on the top row")
	fmt.Println("==============================================")
	{
		g := NewTicTacToe()
		p1 := g.CreateUser("Alice")
		p2 := g.CreateUser("Bob")
		g.CreateGame(p1, p2)

		// X X X
		// O O .
		// . . .
		move(g, p1, 0, 0, X, "Alice")
		move(g, p2, 1, 0, O, "Bob")
		move(g, p1, 0, 1, X, "Alice")
		move(g, p2, 1, 1, O, "Bob")
		won, _, _ := g.PerformMove(p1, 0, 2, X)
		fmt.Printf("  [Alice] move (0,2) sym=X → won=%v\n", won)
		printBoard(g)

		// Attempt move after game is won — must be rejected
		fmt.Print("  Attempt move after win: ")
		_, _, err := g.PerformMove(p2, 2, 2, O)
		if errors.Is(err, ErrGameOver) {
			fmt.Println("correctly rejected with ErrGameOver ✓")
		} else {
			fmt.Printf("UNEXPECTED result: err=%v\n", err)
		}
	}

	fmt.Println("==============================================")
	fmt.Println("Scenario 2: Draw — board fills, no winner")
	fmt.Println("==============================================")
	{
		g := NewTicTacToe()
		p1 := g.CreateUser("Alice")
		p2 := g.CreateUser("Bob")
		g.CreateGame(p1, p2)

		// X O X
		// X O O
		// O X X
		moves := []struct {
			id  int64
			r   int64
			c   int64
			sym Symbol
			lbl string
		}{
			{p1, 0, 0, X, "Alice"}, {p2, 0, 1, O, "Bob"},
			{p1, 0, 2, X, "Alice"}, {p2, 1, 1, O, "Bob"},
			{p1, 1, 0, X, "Alice"}, {p2, 1, 2, O, "Bob"},
			{p1, 2, 1, X, "Alice"}, {p2, 2, 0, O, "Bob"},
			{p1, 2, 2, X, "Alice"},
		}
		var lastWon, lastTerminal bool
		for _, m := range moves {
			lastWon, lastTerminal = move(g, m.id, m.r, m.c, m.sym, m.lbl)
		}
		fmt.Printf("  Final: won=%v terminal=%v\n", lastWon, lastTerminal)
		printBoard(g)
	}

	fmt.Println("==============================================")
	fmt.Println("Scenario 3: Same player tries to go twice")
	fmt.Println("==============================================")
	{
		g := NewTicTacToe()
		p1 := g.CreateUser("Alice")
		p2 := g.CreateUser("Bob")
		g.CreateGame(p1, p2)

		move(g, p1, 0, 0, X, "Alice")
		fmt.Print("  Alice tries to go again: ")
		_, _, err := g.PerformMove(p1, 0, 1, X)
		// state now expects O, so symbol check fires first
		if errors.Is(err, ErrInvalidSymbolForPlayer) {
			fmt.Println("rejected with ErrInvalidSymbolForPlayer ✓")
		} else {
			fmt.Printf("UNEXPECTED: %v\n", err)
		}
	}

	fmt.Println("==============================================")
	fmt.Println("Scenario 4: Move on occupied cell")
	fmt.Println("==============================================")
	{
		g := NewTicTacToe()
		p1 := g.CreateUser("Alice")
		p2 := g.CreateUser("Bob")
		g.CreateGame(p1, p2)

		move(g, p1, 1, 1, X, "Alice")
		fmt.Print("  Bob tries cell (1,1) already taken: ")
		_, _, err := g.PerformMove(p2, 1, 1, O)
		if errors.Is(err, ErrCellOccupied) {
			fmt.Println("rejected with ErrCellOccupied ✓")
		} else {
			fmt.Printf("UNEXPECTED: %v\n", err)
		}
	}

	fmt.Println("==============================================")
	fmt.Println("Scenario 5: Wrong symbol for current turn")
	fmt.Println("==============================================")
	{
		g := NewTicTacToe()
		p1 := g.CreateUser("Alice")
		p2 := g.CreateUser("Bob")
		g.CreateGame(p1, p2)

		fmt.Print("  Bob plays O on X's turn: ")
		_, _, err := g.PerformMove(p2, 0, 0, O)
		if errors.Is(err, ErrInvalidSymbolForPlayer) {
			fmt.Println("rejected with ErrInvalidSymbolForPlayer ✓")
		} else {
			fmt.Printf("UNEXPECTED: %v\n", err)
		}
	}

	fmt.Println("==============================================")
	fmt.Println("Scenario 6: CreateGame with unknown player")
	fmt.Println("==============================================")
	{
		g := NewTicTacToe()
		p1 := g.CreateUser("Alice")
		fmt.Print("  CreateGame with non-existent player 999: ")
		err := g.CreateGame(p1, 999)
		if errors.Is(err, ErrPlayerNotFound) {
			fmt.Println("rejected with ErrPlayerNotFound ✓")
		} else {
			fmt.Printf("UNEXPECTED: %v\n", err)
		}
	}

	fmt.Println("==============================================")
	fmt.Println("Scenario 7: X wins on diagonal")
	fmt.Println("==============================================")
	{
		g := NewTicTacToe()
		p1 := g.CreateUser("Alice")
		p2 := g.CreateUser("Bob")
		g.CreateGame(p1, p2)

		// X . .
		// O X .
		// . O X
		move(g, p1, 0, 0, X, "Alice")
		move(g, p2, 1, 0, O, "Bob")
		move(g, p1, 1, 1, X, "Alice")
		move(g, p2, 2, 1, O, "Bob")
		won, terminal, _ := g.PerformMove(p1, 2, 2, X)
		fmt.Printf("  [Alice] move (2,2) sym=X → won=%v terminal=%v\n", won, terminal)
		printBoard(g)
	}
}
