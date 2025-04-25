package moves

import (
	"errors"
	"fmt"
	"math/rand"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

type PlaceMove struct {
	placements map[models.Coordinates]models.Player
}

func emptyCoordinates(board models.Board) ([]models.Coordinates, error) {
	var coordinates []models.Coordinates

	for row := range board.Size() {
		for column := range board.Size() {
			taken, err := board.IsTaken(row, column)
			if err != nil {
				return nil, fmt.Errorf("could not determine availability: %w", err)
			}

			if !taken {
				coordinates = append(coordinates, models.Coordinates{Row: row, Column: column})
			}
		}
	}

	return coordinates, nil
}

var ErrNotEnoughPlaces = errors.New("is more than the number of available places")

func NewPlaceMove(n int, board models.Board, players []models.Player) (PlaceMove, error) {
	coordinates, err := emptyCoordinates(board)
	if err != nil {
		return PlaceMove{}, err
	}

	if n > len(coordinates) {
		return PlaceMove{}, fmt.Errorf("%d %w", n, ErrNotEnoughPlaces)
	}

	rand.Shuffle(len(coordinates), func(i, j int) {
		coordinates[i], coordinates[j] = coordinates[j], coordinates[i]
	})

	placements := make(map[models.Coordinates]models.Player)

	for i := range n {
		randomPlayer := players[rand.Intn(len(players))]
		placements[coordinates[i]] = randomPlayer
	}

	return PlaceMove{placements: placements}, nil
}

// Apply implements Move.
func (p PlaceMove) Apply(board models.Board) error {
	for coordinates, player := range p.placements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Apply(board); err != nil {
			return err
		}
	}

	return nil
}

// Revert implements Move.
func (p PlaceMove) Revert(board models.Board) error {
	for coordinates, player := range p.placements {
		bm := NewBasicMove(coordinates, player)
		if err := bm.Revert(board); err != nil {
			return err
		}
	}

	return nil
}

func (p PlaceMove) Placements() map[models.Coordinates]models.Player {
	return p.placements
}
