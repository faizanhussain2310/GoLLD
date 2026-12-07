//go:build channel

package main

import (
	"fmt"
	"sync"
)

// MoveRequest is one player's turn, arriving from anywhere (HTTP handler,
// websocket, CLI). The per-request Reply channel returns the result.
type MoveRequest struct {
	PlayerName string
	Reply      chan MoveResult
}

type MoveResult struct {
	PlayerName string
	Position   int // snapshot — never send a *Player across a channel
	Roll       int
	Overshot   bool
	Won        bool
}

// ServeGame is the single game-loop goroutine. All moves funnel through
// one channel — the Game needs no locks because only this goroutine
// ever touches it. Concurrency handled by construction, not locking.
func ServeGame(g *Game, requests <-chan MoveRequest, done chan<- string) {
	for req := range requests {
		p := g.findPlayer(req.PlayerName)
		if p == nil {
			req.Reply <- MoveResult{}
			continue
		}

		if g.winner != nil {
			req.Reply <- MoveResult{PlayerName: p.Name, Position: p.Position, Won: true}
			continue
		}

		roll := g.dice.Roll()
		newPos := p.Position + roll

		if newPos > boardEnd {
			req.Reply <- MoveResult{PlayerName: p.Name, Position: p.Position, Roll: roll, Overshot: true}
			continue
		}

		p.Position = g.board.Resolve(newPos)
		won := g.board.IsWinning(p.Position)
		if won {
			g.winner = p
		}

		req.Reply <- MoveResult{PlayerName: p.Name, Position: p.Position, Roll: roll, Won: won}
		if won {
			done <- p.Name
			return
		}
	}
}

func (g *Game) findPlayer(name string) *Player {
	for _, p := range g.players {
		if p.Name == name {
			return p
		}
	}
	return nil
}

func main() {
	game := NewGame(NormalDice{})
	game.AddSnake(62, 18)
	game.AddSnake(99, 80)
	game.AddLadder(4, 25)
	game.AddLadder(42, 88)
	game.AddPlayer("Faizan")
	game.AddPlayer("Bot")

	requests := make(chan MoveRequest)
	done := make(chan string)

	go ServeGame(game, requests, done)

	// Simulates concurrent API clients hitting the same game. The game
	// itself stays single-threaded — clients only talk to the channel.
	var wg sync.WaitGroup
	for _, name := range []string{"Faizan", "Bot", "Faizan", "Bot"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			req := MoveRequest{PlayerName: name, Reply: make(chan MoveResult, 1)}
			requests <- req
			res := <-req.Reply
			fmt.Printf("%s: rolled %d -> %d (overshot=%v won=%v)\n",
				name, res.Roll, res.Position, res.Overshot, res.Won)
		}(name)
	}
	wg.Wait()
}
