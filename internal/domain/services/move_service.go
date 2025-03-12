package dservices

import "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"

type MoveService struct{}

func NewMoveService() MoveService {
	return MoveService{}
}

func (ms *MoveService) Basic(n int, board models.Board, player models.Player) {
	_ = n
	_ = board
	_ = player

	panic("not implemented")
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
