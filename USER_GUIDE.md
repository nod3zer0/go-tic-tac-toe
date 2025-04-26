# Tic Tac Toe User Guide

This guide explains how to use the Tic Tac Toe game, including gameplay instructions, command-line options, and special commands.

## How to use

1. After running the executable, the game will start.
2. Player 1 and Player 2 will take turns to place their marks (X or O) on the 3x3 grid.
3. The first player to align three marks horizontally, vertically, or diagonally wins the game.
4. Number of players, board size, and winning sequence can be customized using command-line options.

## Command-line options

- `-help`: Show help.
- `-player-count`: Number of players (default is 2).
- `-board-size`: Length and width of the square board (default is 3).
- `-winning-sequence`: Number of matching symbols in a sequence to win (default is 3).

### Example usage

```sh
./bin/tic-tac-toe -player-count=3 -board-size=5 -winning-sequence=4
```

## Special commands during gameplay

| Command  | Example | Description                    |
|----------|---------|--------------------------------|
| Basic    | 0 0     | Adds a symbol to the top-left corner. |
| Swap     | S 4     | Swaps random 4 symbols.        |
| Place    | P 3     | Places random 3 symbols.       |
| Remove   | D 2     | Deletes random 2 symbols.      |
| Rollback | R 1     | Rolls back the last turn.      |
