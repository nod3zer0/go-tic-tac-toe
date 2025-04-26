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

type direction struct {
	row    int
	column int
}

// winnerDirection checks if there is winner for particular direction.
// Returns the symbol of winner, or SymbolUnset if there is no winner yet.
func (os *OutcomeService) winnerDirection(b models.Board, row, column int, direction direction) models.Symbol {
	firstSymbol, firstErr := b.GetSymbol(row, column)
	if firstErr != nil {
		// Assertion that coordinates are within the board.
		panic(firstErr)
	}

	for shift := 1; shift < os.winningSequence; shift++ {
		currentRow := row + shift*direction.row
		currentColumn := column + shift*direction.column
		symbol, err := b.GetSymbol(currentRow, currentColumn)
		if err != nil {
			// Coordinates are out of board, not a winning direction.
			return models.SymbolUnset
		}

		if symbol != firstSymbol {
			// Different symbol found, not a winning direction.
			return models.SymbolUnset
		}
	}

	return firstSymbol
}

// winnerDirections checks if there is winner in either of the possible directions.
// Returns the symbol of winner, or SymbolUnset if there is no winner yet.
func (os *OutcomeService) winnerDirections(b models.Board, row, column int) models.Symbol {
	directions := []direction{
		{row: 0, column: 1},  // right
		{row: 1, column: 0},  // down
		{row: 1, column: 1},  // right and down
		{row: -1, column: 1}, // right and up
	}
	for _, direction := range directions {
		winner := os.winnerDirection(b, row, column, direction)
		if winner != models.SymbolUnset {
			return winner
		}
	}

	return models.SymbolUnset
}

// Winner tries to find a winner on every square on board.
// Returns the symbol of winner, or SymbolUnset if there is no winner yet.
func (os *OutcomeService) Winner(b models.Board) models.Symbol {
	for row := range b.Size() {
		for column := range b.Size() {
			winner := os.winnerDirections(b, row, column)
			if winner != models.SymbolUnset {
				return winner
			}
		}
	}

	return models.SymbolUnset
}
