package main

import (
	"flag"

	aservices "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/application/services"
)

const (
	defaultPlayerCount     = 2
	defaultBoardSize       = 3
	defaultWinningSequence = 3
)

func main() {
	playerCount := flag.Int(
		"player-count",
		defaultPlayerCount,
		"Number of players",
	)
	boardSize := flag.Int(
		"board-size",
		defaultBoardSize,
		"Length and width of square board",
	)
	winningSequence := flag.Int(
		"winning-sequence",
		defaultWinningSequence,
		"Number of matching symbols in a sequence to win",
	)

	ttt := aservices.NewTicTacToe(*playerCount, *boardSize, *winningSequence)

	ttt.Play()
}
