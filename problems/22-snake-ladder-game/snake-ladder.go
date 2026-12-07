package main

import "fmt"

// Game orchestrates turns. It owns the board and players and is the only
// component that mutates player state.
type Game struct {
	board   *Board
	dice    Dice
	players []*Player
	winner  *Player
}

func NewGame(dice Dice) *Game {
	return &Game{board: NewBoard(), dice: dice}
}

func (g *Game) AddSnake(from, to int) error { return g.board.AddSnake(from, to) }
func (g *Game) AddLadder(from, to int) error { return g.board.AddLadder(from, to) }

func (g *Game) AddPlayer(name string) {
	g.players = append(g.players, &Player{Name: name, Position: boardStart})
}

// Play runs the turn loop until someone wins. Returns the winner.
func (g *Game) Play() *Player {
	for g.winner == nil {
		for _, p := range g.players {
			g.takeTurn(p)
			if g.winner != nil {
				return g.winner
			}
		}
	}
	return g.winner
}

func (g *Game) takeTurn(p *Player) {
	roll := g.dice.Roll()
	newPos := p.Position + roll

	// House rule: overshoot beyond 100 means no move (comment it in the round —
	// interviewers ask about this exact edge case).
	if newPos > boardEnd {
		fmt.Printf("%s rolled %d — overshoots, stays at %d\n", p.Name, roll, p.Position)
		return
	}

	p.Position = g.board.Resolve(newPos)
	fmt.Printf("%s rolled %d and moved to %d\n", p.Name, roll, p.Position)

	if g.board.IsWinning(p.Position) {
		g.winner = p
	}
}
