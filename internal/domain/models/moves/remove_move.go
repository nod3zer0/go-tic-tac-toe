package moves

import (
	"fmt"
	"math/rand"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

// RemoveMove represents a move that removes symbols from the board.
// It stores the coordinates and the associated players whose symbols are removed.
type RemoveMove struct {
	placements map[models.Coordinates]models.Player
}

// fullCoordinates retrieves all coordinates on the board that are currently occupied by a symbol.
func fullCoordinates(board models.Board) ([]models.Coordinates, error) {
	var coordinates []models.Coordinates

	// Iterate over all rows and columns of the board.
	for row := range board.Size() {
		for column := range board.Size() {
			// Check if the current position is taken.
			taken, err := board.IsTaken(row, column)
			if err != nil {
				return nil, fmt.Errorf("could not determine availability: %w", err)
			}
			// If the position is taken, add it to the list of coordinates.
			if taken {
				coordinates = append(coordinates, models.Coordinates{Row: row, Column: column})
			}
		}
	}

	return coordinates, nil
}

// NewRemoveMove creates a new RemoveMove instance.
// It selects `n` random coordinates from the board and stores the associated players.
func NewRemoveMove(n int, board models.Board) (RemoveMove, error) {
	// Get all occupied coordinates on the board.
	coordinates, err := fullCoordinates(board)
	if err != nil {
		return RemoveMove{}, err
	}

	// Ensure there are enough coordinates to remove `n` symbols.
	if n > len(coordinates) {
		return RemoveMove{}, fmt.Errorf("%d %w", n, ErrNotEnoughPlaces)
	}

	// Shuffle the coordinates to randomize the selection.
	rand.Shuffle(len(coordinates), func(i, j int) {
		coordinates[i], coordinates[j] = coordinates[j], coordinates[i]
	})

	// Create a map to store the selected coordinates and their associated players.
	placements := make(map[models.Coordinates]models.Player)

	// Select the first `n` coordinates and store their associated players.
	for i := range n {
		symbol, err := board.GetSymbol(coordinates[i].Row, coordinates[i].Column)
		if err != nil {
			return RemoveMove{}, fmt.Errorf("could not get symbol: %w", err)
		}

		placements[coordinates[i]] = models.Player{
			Symbol: symbol,
		}
	}

	return RemoveMove{placements: placements}, nil
}

// Apply removes the symbols from the board at the stored coordinates.
// It uses BasicMove to revert the symbols at the specified coordinates.
func (p RemoveMove) Apply(board models.Board) error {
	for coordinates, player := range p.placements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Revert(board); err != nil {
			return err
		}
	}

	return nil
}

// Revert restores the symbols on the board at the stored coordinates.
// It uses BasicMove to apply the symbols back to the specified coordinates.
func (p RemoveMove) Revert(board models.Board) error {
	for coordinates, player := range p.placements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Apply(board); err != nil {
			return err
		}
	}

	return nil
}

// Placements returns the map of coordinates and players affected by the RemoveMove.
func (p RemoveMove) Placements() map[models.Coordinates]models.Player {
	return p.placements
}
