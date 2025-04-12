# Tic Tac Toe

This project implements a tic tac toe multiplayer game variation.

## Team members

- Jakub Suchánek (524721) - @xsuchan5
- Stanislav Zeman (524881) - @xzeman7
- Šimon Brauner (525160) - @xbrauner
- René Češka (524992) - @xceska3

## Assignment

The projects assignment can be found under the
[RedHat assignments](https://gitlab.fi.muni.cz/pv260/RedHat/assignments/-/blob/main/ASSIGNMENT-01.md?ref_type=heads)
project.

## Prerequisites

- Go 1.24.1 or higher
- GNU Make

## How to build

1. Open a terminal or command prompt.
2. Navigate to the project directory:
3. Build the project using `make`:
   ```sh
   make build
   ```
4. The executable will be located in the `bin` directory:
   ```sh
   ./bin/tic-tac-toe
   ```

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

## Commands

| Move     | Example | Meaning                        |
|----------|---------|--------------------------------|
| Basic    | 0 0     | adds symbol to top left corner |
| Swap     | S 4     | swaps random 4 symbols         |
| Place    | P 3     | places random 3 symbols        |
| Remove   | D 2     | deletes random 2 symbols       |
| Rollback | R 1     | rolls back last turn           |

### Lint the code

To lint the code using `golangci-lint`, run:
```sh
make lint
```

### Run tests

To run the tests with race detection and coverage report, run:
```sh
make test
```

