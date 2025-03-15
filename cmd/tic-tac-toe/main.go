package main

import (
	"flag"
	"log"
	"os"

	aservices "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/application/services"
)

const (
	minimalPlayerCount     = 2
	minimalBoardSize       = 3
	minimalWinningSequence = 3
)

func main() {
	help := flag.Bool(
		"help",
		false,
		"Show help",
	)
	playerCount := flag.Int(
		"player-count",
		minimalPlayerCount,
		"Number of players",
	)
	boardSize := flag.Int(
		"board-size",
		minimalBoardSize,
		"Length and width of square board",
	)
	winningSequence := flag.Int(
		"winning-sequence",
		minimalWinningSequence,
		"Number of matching symbols in a sequence to win",
	)

	flag.Parse()

	if *help {
		flag.PrintDefaults()
		return
	}

	if *playerCount < minimalPlayerCount {
		log.Fatalf("Player count must be at least %d.", minimalPlayerCount)
	}

	if *boardSize < minimalBoardSize {
		log.Fatalf("Board size must be at least %d.", minimalBoardSize)
	}

	if *winningSequence < minimalWinningSequence {
		log.Fatalf("Winning sequence must be at least %d.", minimalWinningSequence)
	}

	ttt := aservices.NewTicTacToe(*playerCount, *boardSize, *winningSequence)

	ttt.Play(os.Stdin, os.Stdout)
}
