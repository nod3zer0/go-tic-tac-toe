package moves

import (
	"fmt"
	"math/rand"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

type RemoveMove struct {
	placements map[models.Coordinates]models.Player
}

func fullCoordinates(board models.Board) ([]models.Coordinates, error) {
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

func NewRemoveMove(n int, board models.Board) (RemoveMove, error) {
	coordinates, err := fullCoordinates(board)
	if err != nil {
		return RemoveMove{}, err
	}

	if n > len(coordinates) {
		return RemoveMove{}, fmt.Errorf("%d %w", n, ErrNotEnoughPlaces)
	}

	rand.Shuffle(len(coordinates), func(i, j int) {
		coordinates[i], coordinates[j] = coordinates[j], coordinates[i]
	})

	placements := make(map[models.Coordinates]models.Player)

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

// Apply implements Move.
func (p RemoveMove) Apply(board models.Board) error {
	for coordinates, player := range p.placements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Revert(board); err != nil {
			return err
		}
	}

	return nil
}

// Revert implements Move.
func (p RemoveMove) Revert(board models.Board) error {
	for coordinates, player := range p.placements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Apply(board); err != nil {
			return err
		}
	}

	return nil
}

func (p RemoveMove) Placements() map[models.Coordinates]models.Player {
	return p.placements
}
