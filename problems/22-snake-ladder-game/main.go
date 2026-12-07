//go:build !channel

package main

func main() {
	game := NewGame(NormalDice{})

	game.AddSnake(62, 18)
	game.AddSnake(99, 80)
	game.AddLadder(4, 25)
	game.AddLadder(42, 88)

	game.AddPlayer("Faizan")
	game.AddPlayer("Bot")

	_ = game.Play()
}
