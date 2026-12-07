Functional Requirements
- The Tic-Tac-Toe game should be played on a 3x3 grid.
- Two players take turns marking their symbols (X or O) on the grid.
- The first player to get three of their symbols in a row (horizontally, vertically, or diagonally) wins the game.
- If all the cells on the grid are filled and no player has won, the game ends in a draw.
- The game should have a user interface to display the grid and allow players to make their moves.
- The game should handle player turns and validate moves to ensure they are legal.
- The game should detect and announce the winner or a draw at the end of the game.

Phase 1
Clarifications: 
- Regarding the user interface, i think it will be a simple command-line interface, where players enter their moves as coordinates.
- Since this is a tic-tac-toe game, which means we have upto 3x3 grid, so for checking winning conditions, will just do a brute-force check.
- I will be maintaining a state for both cross and noughts. So a user will move from one symbol to the other as they take turns.
- We are not providing the support of undo the move made by the player.
- Assuming player1 will always be the first player to move and its always X.
- Assuming only one game instance will be running at a time.


Phase 2
Entitites: 
- Grid(map[int64]Player)
- Player(id, name)
- PlayerManager(map[id]Player)
- Symbol(Enum)
- GameState(symbol)
- TicTacToeGame(Grid, PlayerManager)


Phase 3
Relationships:
- PlayerManager manages Players
- Player has a symbol


Phase 4
Core Data Structures:
- Map for storing the grid state
- State Pattern for managing the game state


Phase 5
Public API: 
- CreateUser(name) (id)
- CreateGame(player1, player2) (error)
- PerformMove(playerId, row, col, symbol) (bool, error)
- GetGameState() ([][]Array)
