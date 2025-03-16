package moves

import (
	"fmt"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

var _ Move = &RollabackMove{}

type RollabackMove struct {
	moves []Move
}

func NewRollbackMove(moves []Move) RollabackMove {
	return RollabackMove{
		moves: moves,
	}
}

// Apply implements Move.
func (rm RollabackMove) Apply(b models.Board) error {
	for _, m := range rm.moves {
		err := m.Revert(b)
		if err != nil {
			return fmt.Errorf("failed reverting move: %w", err)
		}
	}

	return nil
}

// Revert implements Move.
// For the sake of sensible gameplay, the rollback move itself is not revertable.
func (rm RollabackMove) Revert(models.Board) error {
	return nil
}
