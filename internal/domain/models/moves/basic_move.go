package moves

import (
	"fmt"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

var _ Move = &BasicMove{}

type BasicMove struct {
	coordinates models.Coordinates
	player      models.Player
}

func NewBasicMove(coordinates models.Coordinates, player models.Player) BasicMove {
	return BasicMove{
		coordinates: coordinates,
		player:      player,
	}
}

// Apply implements Move.
func (bm BasicMove) Apply(b models.Board) error {
	isTaken, err := b.IsTaken(bm.coordinates.Row, bm.coordinates.Column)
	if err != nil {
		return fmt.Errorf("failed to check symbol presence: %w", err)
	}

	if isTaken {
		return models.ErrSymbolPlaced
	}

	err = b.SetSymbol(bm.coordinates.Row, bm.coordinates.Column, bm.player.Symbol)
	if err != nil {
		return fmt.Errorf("failed to get symbol: %w", err)
	}

	return nil
}

// Revert implements Move.
func (bm BasicMove) Revert(b models.Board) error {
	err := b.SetSymbol(bm.coordinates.Row, bm.coordinates.Column, models.SymbolUnset)
	if err != nil {
		return fmt.Errorf("failed setting symbol: %w", err)
	}

	return nil
}
