package dservices

import (
	"fmt"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models/moves"
)

type MoveService struct {
	moves []moves.Move
}

func NewMoveService() MoveService {
	return MoveService{}
}

func (ms *MoveService) Basic(row, column int, board models.Board, player models.Player) error {
	c := models.NewCoordinates(row, column)
	m := moves.NewBasicMove(c, player)

	err := m.Apply(board)
	if err != nil {
		return fmt.Errorf("could not apply basic move: %w", err)
	}

	ms.moves = append(ms.moves, m)
	return nil
}

func (ms *MoveService) Swap(n int, board models.Board, player models.Player) {
	_ = n
	_ = board
	_ = player

	panic("not implemented")
}

func (ms *MoveService) Place(n int, board models.Board, player models.Player) {
	_ = n
	_ = board
	_ = player

	panic("not implemented")
}

func (ms *MoveService) Remove(n int, board models.Board, player models.Player) {
	_ = n
	_ = board
	_ = player

	panic("not implemented")
}

func (ms *MoveService) Rollback(n int, board models.Board) error {
	moveIndex := len(ms.moves) - n - 1
	rollbackableMoves := ms.moves[moveIndex:]
	m := moves.NewRollbackMove(rollbackableMoves)

	err := m.Apply(board)
	if err != nil {
		return fmt.Errorf("could not apply rollback move: %w", err)
	}

	ms.moves = ms.moves[:moveIndex]
	return nil
}
