package moves

import (
	"errors"
	"fmt"
	"math/rand"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

type SwapMove struct {
	originalPlacements map[models.Coordinates]models.Player
	placements         map[models.Coordinates]models.Player
}

func takenCoordinates(board models.Board) ([]models.Coordinates, error) {
	var coordinates []models.Coordinates

	for row := range board.Size() {
		for column := range board.Size() {
			taken, err := board.IsTaken(row, column)
			if err != nil {
				return nil, fmt.Errorf("could not determine availability: %w", err)
			}

			if taken {
				coordinates = append(coordinates, models.Coordinates{Row: row, Column: column})
			}
		}
	}

	return coordinates, nil
}

var ErrNotEnoughSymbolsPlaced = errors.New("is more than the number of symbols placed")

var ErrSwapNumberTooLow = errors.New("must be greater than 1")

func NewSwapMove(n int, board models.Board) (SwapMove, error) {
	if n <= 1 {
		return SwapMove{}, fmt.Errorf("%d %w", n, ErrSwapNumberTooLow)
	}

	originalCoordinates, err := takenCoordinates(board)
	if err != nil {
		return SwapMove{}, err
	}

	if n > len(originalCoordinates) {
		return SwapMove{}, fmt.Errorf("%d %w", n, ErrNotEnoughSymbolsPlaced)
	}

	rand.Shuffle(len(originalCoordinates), func(i, j int) {
		originalCoordinates[i], originalCoordinates[j] = originalCoordinates[j], originalCoordinates[i]
	})

	coordinates := make([]models.Coordinates, len(originalCoordinates))
	copy(coordinates, originalCoordinates)

	rand.Shuffle(n, func(i, j int) {
		coordinates[i], coordinates[j] = coordinates[j], coordinates[i]
	})

	placements := make(map[models.Coordinates]models.Player)
	originalPlacements := make(map[models.Coordinates]models.Player)

	for i := range n {
		originalSymbol, err := board.GetSymbolCoords(originalCoordinates[i])
		if err != nil {
			return SwapMove{}, fmt.Errorf("could not get symbol: %w", err)
		}

		symbol, err := board.GetSymbolCoords(coordinates[i])
		if err != nil {
			return SwapMove{}, fmt.Errorf("could not get symbol: %w", err)
		}

		originalPlacements[originalCoordinates[i]] = models.NewPlayer(originalSymbol)
		placements[originalCoordinates[i]] = models.NewPlayer(symbol)
	}

	return SwapMove{originalPlacements: originalPlacements, placements: placements}, nil
}

// Apply implements Move.
func (p SwapMove) Apply(board models.Board) error {
	for coordinates, player := range p.originalPlacements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Revert(board); err != nil {
			return err
		}
	}

	for coordinates, player := range p.placements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Apply(board); err != nil {
			return err
		}
	}

	return nil
}

// Revert implements Move.
func (p SwapMove) Revert(board models.Board) error {
	for coordinates, player := range p.placements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Revert(board); err != nil {
			return err
		}
	}

	for coordinates, player := range p.originalPlacements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Apply(board); err != nil {
			return err
		}
	}

	return nil
}
