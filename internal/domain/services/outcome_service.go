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
			// Coordinates are out of board, not a winning direction.
			return ""
		}

		if symbol != firstSymbol {
			// Different symbol found, not a winning direction.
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
		func(row, column int, shift int) (int, int) { return row - shift, column + shift },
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
	for row := range b.Size() {
		for column := range b.Size() {
			winner := os.winnerDirections(b, row, column)
			if winner != "" {
				return winner
			}
		}
	}

	return ""
}
