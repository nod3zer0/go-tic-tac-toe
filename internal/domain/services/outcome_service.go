package dservices

import (
	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

type OutcomeService struct {
	winningSequence int
}

func NewOutcomeService(winningSequence int) OutcomeService {
	return OutcomeService{
		winningSequence: winningSequence,
	}
}

type directionFunction func(int, int, int) (int, int)

func (os *OutcomeService) winnerDirection(b models.Board, row, column int, direction directionFunction) models.Symbol {
	currentRow, currentColumn := direction(row, column, 0)
	firstSymbol, firstErr := b.GetSymbol(currentRow, currentColumn)
	if firstErr != nil {
		// Assertion that coordinates are within the board.
		panic(firstErr)
	}

	for shift := 1; shift < os.winningSequence; shift++ {
		currentRow, currentColumn = direction(row, column, shift)
		symbol, err := b.GetSymbol(currentRow, currentColumn)
		if err != nil {
			// Assertion that coordinates are within the board.
			panic(err)
		}

		if symbol != firstSymbol {
			return ""
		}
	}

	return firstSymbol
}

func (os *OutcomeService) winnerDirections(b models.Board, row, column int) models.Symbol {
	directions := []directionFunction{
		func(row, column int, shift int) (int, int) { return row, column + shift },
		func(row, column int, shift int) (int, int) { return row + shift, column },
		func(row, column int, shift int) (int, int) { return row + shift, column + shift },
		func(row, column int, shift int) (int, int) {
			return row + os.winningSequence - 1 - shift, column + shift
		},
	}
	for _, direction := range directions {
		winner := os.winnerDirection(b, row, column, direction)
		if winner != "" {
			return winner
		}
	}

	return ""
}

func (os *OutcomeService) Winner(b models.Board) models.Symbol {
	for row := 0; row <= b.Size()-os.winningSequence; row++ {
		for column := 0; column <= b.Size()-os.winningSequence; column++ {
			winner := os.winnerDirections(b, row, column)
			if winner != "" {
				return winner
			}
		}
	}

	return ""
}
