Snake & Ladder — LLD (1 YOE)

Functional Requirements:
- 10x10 board, positions 1..100, linear movement
- Snakes pull you down, ladders take you up
- 2+ players take turns rolling a die; first to exactly 100 wins
- Overshooting 100 = no move (house rule, stated in round)

Clarifications (Phase 1):
- Board setup (snakes/ladders) hardcoded at start
- Turn-based, single-threaded game loop

Entities (Phase 2):
- Jump {from, to}     — snake or ladder; one struct, direction of jump tells which
- Board               — owns jumps map[startCell]Jump + all placement rules
- Player {name, position}
- Dice (interface)    — NormalDice impl
- Game                — orchestrates turns, mutates players, detects winner

Design Decisions:
- Linear position 1..100, NOT row/col — dice math is linear; row/col derivable for display only
- One Jump type instead of Snake+Ladder structs — identical shape, only validation differs
- Board owns validation (bounds, direction, occupied cell) — Game just orchestrates
- jumps keyed by start cell → O(1) lookup on landing
- No uuid/IDs — never read anywhere
- Overshoot rule: exact roll not needed, but >100 means no move

Public APIs (Phase 5):
- AddSnake(from, to), AddLadder(from, to)  — error
- AddPlayer(name)
- Play() *Player

Extensibility answers:
- Dice interface → loaded/crooked dice, deterministic test dice
- House rules (bounce-back, exact-roll) → change takeTurn only, Board untouched
- Bigger board → boardEnd constant
- Snake/ladder chains (jump lands on another jump) → loop Resolve until fixpoint
- Multi-board / difficulty levels → Board constructor takes config
- Concurrency (if asked) → single Game mutex around takeTurn; turn loop is inherently serial

Trade-offs:
- jumps map lookup O(1) vs scanning lists — map wins, cells are unique keys
- No persistence/undo — YAGNI for a game round
