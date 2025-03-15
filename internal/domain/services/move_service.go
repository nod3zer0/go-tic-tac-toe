package dservices

import (
	"fmt"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

type MoveService struct{}

func NewMoveService() MoveService {
	return MoveService{}
}

func (ms *MoveService) Basic(row, column int, board models.Board, player models.Player) error {
	isTaken, err := board.IsTaken(row, column)
	if err != nil {
		return fmt.Errorf("failed to check symbol presence: %w", err)
	}
	if isTaken {
		return models.ErrSymbolPlaced
	}

	err = board.SetSymbol(row, column, player.Symbol)
	if err != nil {
		return fmt.Errorf("failed to get symbol: %w", err)
	}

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

func (ms *MoveService) Rollback(n int, board models.Board, player models.Player) {
	_ = n
	_ = board
	_ = player

	panic("not implemented")
}
